package dashboard

import (
	"log/slog"
	"net/http"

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
	mux.Handle("GET /api/dashboard", h.auth.RequireManager(http.HandlerFunc(h.dashboard)))
}

func (h *Handler) dashboard(w http.ResponseWriter, r *http.Request) {
	account, _ := accounts.FromContext(r.Context())
	result, err := h.service.dashboard(r.Context(), account.Viewer())
	if err != nil {
		h.logger.Error("falha no painel", "error", err)
		httpapi.WriteError(w, http.StatusInternalServerError, "internal",
			"Algo deu errado. Tente de novo em instantes.")
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, result)
}
