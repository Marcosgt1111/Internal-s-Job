package promotions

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

// Register publica as rotas. Todas são só de administradores: líderes recebem 403.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("GET /api/employees/{id}/promotion", h.auth.RequireAdmin(http.HandlerFunc(h.evaluate)))
	mux.Handle("POST /api/employees/{id}/promotions", h.auth.RequireAdmin(http.HandlerFunc(h.create)))
	mux.Handle("POST /api/promotions/{id}/cancel", h.auth.RequireAdmin(http.HandlerFunc(h.cancel)))
}

func (h *Handler) evaluate(w http.ResponseWriter, r *http.Request) {
	id, ok := h.pathID(w, r, ErrNotFound)
	if !ok {
		return
	}
	result, err := h.service.evaluate(r.Context(), viewerOf(r), id)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	id, ok := h.pathID(w, r, ErrNotFound)
	if !ok {
		return
	}
	var body promotionRequest
	if !httpapi.DecodeJSON(w, r, &body) {
		return
	}
	created, err := h.service.create(r.Context(), viewerOf(r), id, body, h.auth.Client(r))
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusCreated, createdResponse{ID: created})
}

func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	id, ok := h.pathID(w, r, ErrPromotionGone)
	if !ok {
		return
	}
	var body cancelRequest
	if !httpapi.DecodeJSON(w, r, &body) {
		return
	}
	if err := h.service.cancel(r.Context(), viewerOf(r), id, body, h.auth.Client(r)); err != nil {
		h.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) pathID(w http.ResponseWriter, r *http.Request, notFound error) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.writeError(w, notFound)
		return 0, false
	}
	return id, true
}

func viewerOf(r *http.Request) accounts.Viewer {
	account, _ := accounts.FromContext(r.Context())
	return account.Viewer()
}

// writeError responde os erros que a pessoa pode resolver. Os demais vão para o log.
func (h *Handler) writeError(w http.ResponseWriter, err error) {
	var field *httpapi.FieldError
	switch {
	case errors.As(err, &field):
		httpapi.WriteError(w, http.StatusUnprocessableEntity, field.Code, field.Message)
	case errors.Is(err, ErrNotFound):
		httpapi.WriteError(w, http.StatusNotFound, "employee_not_found", "Colaborador não encontrado.")
	case errors.Is(err, ErrPromotionGone):
		httpapi.WriteError(w, http.StatusNotFound, "promotion_not_found", "Promoção não encontrada.")
	case errors.Is(err, ErrSelf):
		httpapi.WriteError(w, http.StatusForbidden, "self_promotion",
			"Ninguém avalia a própria promoção. Peça a outro administrador.")
	case errors.Is(err, ErrInactive):
		httpapi.WriteError(w, http.StatusConflict, "employee_inactive", "A conta desta pessoa está desativada.")
	case errors.Is(err, ErrStale):
		httpapi.WriteError(w, http.StatusConflict, "stale",
			"O cargo ou a remuneração mudou depois que você abriu a tela. Confira a comparação atualizada e registre de novo.")
	case errors.Is(err, ErrNoDate):
		httpapi.WriteError(w, http.StatusConflict, "no_date",
			"Ainda não há data de vigência possível: ela precisa ser posterior à admissão e à última promoção.")
	case errors.Is(err, ErrNotCancelable):
		httpapi.WriteError(w, http.StatusConflict, "not_cancelable",
			"Esta promoção não pode mais ser anulada. Só a última, em até 30 dias depois do registro.")
	default:
		h.logger.Error("falha em promoções", "error", err)
		httpapi.WriteError(w, http.StatusInternalServerError, "internal", "Algo deu errado. Tente de novo em instantes.")
	}
}
