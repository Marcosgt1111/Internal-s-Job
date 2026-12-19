package employees

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"internaljobsite/internal/accounts"
	"internaljobsite/internal/platform/httpapi"
)

type Handler struct {
	service *Service
	auth    *accounts.Handler
	logger  *slog.Logger
}

func NewHandler(service *Service, auth *accounts.Handler, logger *slog.Logger) *Handler {
	return &Handler{service: service, auth: auth, logger: logger}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("GET /api/me", h.auth.RequireSession(http.HandlerFunc(h.me)))
	mux.Handle("GET /api/employees", h.auth.RequireManager(http.HandlerFunc(h.list)))
	mux.Handle("GET /api/employees/{id}", h.auth.RequireManager(http.HandlerFunc(h.profile)))
	mux.Handle("GET /api/employees/options", h.auth.RequireAdmin(http.HandlerFunc(h.options)))
	mux.Handle("POST /api/employees", h.auth.RequireAdmin(http.HandlerFunc(h.create)))
	mux.Handle("PUT /api/employees/{id}", h.auth.RequireAdmin(http.HandlerFunc(h.update)))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.list(r.Context(), viewerOf(r))
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, list)
}

func (h *Handler) profile(w http.ResponseWriter, r *http.Request) {
	id, err := employeeID(r)
	if err != nil {
		h.writeError(w, err)
		return
	}
	result, err := h.service.profile(r.Context(), viewerOf(r), id)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, result)
}

// me responde com o cadastro da sessão: nenhum id vem do endereço.
func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.me(r.Context(), viewerOf(r).EmployeeID)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) options(w http.ResponseWriter, r *http.Request) {
	options, err := h.service.options(r.Context())
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, options)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var body employeeRequest
	if !httpapi.DecodeJSON(w, r, &body) {
		return
	}
	admin, _ := accounts.FromContext(r.Context())
	id, err := h.service.create(r.Context(), admin.UserID, body, h.auth.Client(r))
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, createdResponse{ID: id})
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := employeeID(r)
	if err != nil {
		h.writeError(w, err)
		return
	}
	var body employeeRequest
	if !httpapi.DecodeJSON(w, r, &body) {
		return
	}
	admin, _ := accounts.FromContext(r.Context())
	if err := h.service.update(r.Context(), admin.UserID, id, body, h.auth.Client(r)); err != nil {
		h.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func viewerOf(r *http.Request) accounts.Viewer {
	account, _ := accounts.FromContext(r.Context())
	return account.Viewer()
}

func employeeID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, ErrNotFound
	}
	return id, nil
}

// writeError responde os erros que a pessoa pode resolver. Os demais vão para o log.
func (h *Handler) writeError(w http.ResponseWriter, err error) {
	var field *httpapi.FieldError
	switch {
	case errors.As(err, &field):
		httpapi.WriteError(w, http.StatusUnprocessableEntity, field.Code, field.Message)
	case errors.Is(err, ErrNotFound):
		httpapi.WriteError(w, http.StatusNotFound, "employee_not_found", "Colaborador não encontrado.")
	case errors.Is(err, ErrNoRecord):
		httpapi.WriteError(w, http.StatusNotFound, "no_employee_record",
			"Sua conta não tem cadastro de colaborador.")
	case errors.Is(err, ErrEmailTaken):
		httpapi.WriteError(w, http.StatusConflict, "email_taken", "Este e-mail já é usado por outra conta.")
	case errors.Is(err, ErrPositionLocked):
		httpapi.WriteError(w, http.StatusConflict, "position_locked",
			"O cargo não pode mais ser corrigido aqui: a pessoa já tem feedback ou promoção.")
	case errors.Is(err, ErrUnknownOption):
		httpapi.WriteError(w, http.StatusUnprocessableEntity, "unknown_option",
			"O time ou o cargo escolhido não existe mais. Recarregue a página.")
	default:
		h.logger.Error("falha em colaboradores", "error", err)
		httpapi.WriteError(w, http.StatusInternalServerError, "internal",
			"Algo deu errado. Tente de novo em instantes.")
	}
}
