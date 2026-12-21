package accounts

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/netip"
	"strconv"

	"internaljobsite/internal/platform/httpapi"
)

// O prefixo __Host- faz o navegador exigir Secure, Path=/ e nenhum domínio: outro subdomínio
// não consegue plantar um cookie com este nome. Navegadores aceitam Secure em http://localhost.
const cookieName = "__Host-ijs_session"

type Handler struct {
	service    *Service
	logger     *slog.Logger
	trustProxy bool
	publicURL  string
}

// NewHandler recebe publicURL já conferida pelo config (APP_PUBLIC_URL), sem barra no fim.
func NewHandler(service *Service, logger *slog.Logger, trustProxy bool, publicURL string) *Handler {
	return &Handler{service: service, logger: logger, trustProxy: trustProxy, publicURL: publicURL}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/login", h.login)
	mux.HandleFunc("POST /api/auth/logout", h.logout)
	mux.Handle("GET /api/auth/session", h.RequireSession(http.HandlerFunc(h.session)))

	mux.HandleFunc("POST /api/auth/password-link/check", h.checkPasswordLink)
	mux.HandleFunc("POST /api/auth/password", h.setPassword)
	mux.Handle("GET /api/accounts", h.RequireAdmin(http.HandlerFunc(h.listAccounts)))
	mux.Handle("POST /api/accounts/{id}/password-link", h.RequireAdmin(http.HandlerFunc(h.createPasswordLink)))
	mux.Handle("POST /api/accounts/{id}/deactivate", h.RequireAdmin(http.HandlerFunc(h.deactivate)))
	mux.Handle("POST /api/accounts/{id}/reactivate", h.RequireAdmin(http.HandlerFunc(h.reactivate)))
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var body loginRequest
	if !httpapi.DecodeJSON(w, r, &body) {
		return
	}

	token, err := h.service.Login(r.Context(), body.Email, body.Password, sessionToken(r), h.Client(r))
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		httpapi.WriteError(w, http.StatusUnauthorized, "invalid_credentials", "E-mail ou senha incorretos.")
		return
	case errors.Is(err, ErrTooManyAttempts):
		h.logger.Warn("login bloqueado por excesso de tentativas", "ip", httpapi.ClientIP(r, h.trustProxy))
		w.Header().Set("Retry-After", strconv.Itoa(int(attemptWindow.Seconds())))
		httpapi.WriteError(w, http.StatusTooManyRequests, "too_many_attempts",
			"Muitas tentativas. Aguarde 15 minutos e tente de novo.")
		return
	case err != nil:
		h.internalError(w, "login", err)
		return
	}

	account, err := h.service.Authenticate(r.Context(), token)
	if err != nil {
		h.internalError(w, "login", err)
		return
	}
	setCookie(w, token, int(sessionMaxAge.Seconds()))
	writeAccount(w, account)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Logout(r.Context(), sessionToken(r), h.Client(r)); err != nil {
		h.internalError(w, "logout", err)
		return
	}
	setCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) session(w http.ResponseWriter, r *http.Request) {
	account, _ := FromContext(r.Context())
	writeAccount(w, account)
}

type contextKey struct{}

// FromContext devolve a pessoa logada. Só existe em rotas protegidas por RequireSession.
func FromContext(ctx context.Context) (Account, bool) {
	account, ok := ctx.Value(contextKey{}).(Account)
	return account, ok
}

// RequireSession protege uma rota: sem sessão válida, responde 401.
func (h *Handler) RequireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		account, err := h.service.Authenticate(r.Context(), sessionToken(r))
		if errors.Is(err, ErrNoSession) {
			writeNoSession(w)
			return
		}
		if err != nil {
			h.internalError(w, "sessão", err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, account)))
	})
}

// RequireAdmin protege uma rota só de administradores: os demais recebem 403.
func (h *Handler) RequireAdmin(next http.Handler) http.Handler {
	return h.requireRole(next, Account.IsAdmin, "Só administradores podem fazer isso.")
}

// RequireManager protege uma rota de administradores e líderes. Quais pessoas cada um vê é
// decidido na consulta ao banco.
func (h *Handler) RequireManager(next http.Handler) http.Handler {
	return h.requireRole(next, func(a Account) bool { return a.IsAdmin() || a.IsLeader },
		"Só administradores e líderes podem fazer isso.")
}

func (h *Handler) requireRole(next http.Handler, allowed func(Account) bool, message string) http.Handler {
	return h.RequireSession(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if account, _ := FromContext(r.Context()); !allowed(account) {
			httpapi.WriteError(w, http.StatusForbidden, "forbidden", message)
			return
		}
		next.ServeHTTP(w, r)
	}))
}

// Client diz de onde veio a requisição, para a auditoria.
func (h *Handler) Client(r *http.Request) Client {
	client := Client{UserAgent: r.UserAgent()}
	if ip, err := netip.ParseAddr(httpapi.ClientIP(r, h.trustProxy)); err == nil {
		client.IP = &ip
	}
	return client
}

// internalError registra a causa no log e responde sem detalhes.
func (h *Handler) internalError(w http.ResponseWriter, action string, err error) {
	h.logger.Error("falha em contas", "action", action, "error", err)
	httpapi.WriteError(w, http.StatusInternalServerError, "internal", "Algo deu errado. Tente de novo em instantes.")
}

func writeNoSession(w http.ResponseWriter) {
	httpapi.WriteError(w, http.StatusUnauthorized, "no_session", "Entre na sua conta para continuar.")
}

func writeAccount(w http.ResponseWriter, account Account) {
	httpapi.WriteJSON(w, http.StatusOK, sessionResponse{
		Name: account.Name, Email: account.Email, Role: account.Role,
		IsLeader: account.IsLeader, EmployeeID: account.EmployeeID,
	})
}

func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

// setCookie: HttpOnly esconde o token do JavaScript e SameSite=Lax não o envia em POST de
// outros sites. Com maxAge negativo, o navegador apaga o cookie.
func setCookie(w http.ResponseWriter, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
}
