package reviews

import (
	"context"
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
	mux.Handle("POST /api/employees/{id}/reviews",
		h.auth.RequireManager(h.save(http.StatusCreated, h.service.create)))
	mux.Handle("PUT /api/reviews/{id}", h.auth.RequireManager(h.save(http.StatusOK, h.service.update)))
}

// save atende o registro e a correção. O id da rota é o da pessoa no registro e o do feedback
// na correção.
func (h *Handler) save(status int, action func(
	ctx context.Context, viewer accounts.Viewer, id int64, body reviewRequest, client accounts.Client,
) (savedResponse, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			h.writeError(w, ErrNotFound)
			return
		}
		var body reviewRequest
		if !httpapi.DecodeJSON(w, r, &body) {
			return
		}
		account, _ := accounts.FromContext(r.Context())
		saved, err := action(r.Context(), account.Viewer(), id, body, h.auth.Client(r))
		if err != nil {
			h.writeError(w, err)
			return
		}
		httpapi.WriteJSON(w, status, saved)
	})
}

// writeError responde os erros que a pessoa pode resolver. Os demais vão para o log.
func (h *Handler) writeError(w http.ResponseWriter, err error) {
	var field *httpapi.FieldError
	switch {
	case errors.As(err, &field):
		httpapi.WriteError(w, http.StatusUnprocessableEntity, field.Code, field.Message)
	case errors.Is(err, ErrNotFound):
		httpapi.WriteError(w, http.StatusNotFound, "employee_not_found", "Colaborador não encontrado.")
	case errors.Is(err, ErrSelfReview):
		httpapi.WriteError(w, http.StatusForbidden, "self_review", "Ninguém registra o próprio feedback.")
	case errors.Is(err, ErrHasLeader):
		httpapi.WriteError(w, http.StatusForbidden, "has_leader", "Quem registra o feedback desta pessoa é o líder do time.")
	case errors.Is(err, ErrInactive):
		httpapi.WriteError(w, http.StatusConflict, "employee_inactive", "A conta desta pessoa está desativada.")
	case errors.Is(err, ErrDateTaken):
		httpapi.WriteError(w, http.StatusConflict, "date_taken",
			"Já existe um feedback desta pessoa nesta data. Confira o perfil antes de registrar outro.")
	case errors.Is(err, ErrNoDateLeft):
		httpapi.WriteError(w, http.StatusConflict, "no_date_left",
			"Ainda não há data disponível para um novo feedback desta pessoa.")
	case errors.Is(err, ErrLocked):
		httpapi.WriteError(w, http.StatusConflict, "review_locked",
			"Este feedback não pode mais ser corrigido. Só quem registrou corrige, em até 24 horas e enquanto ele for o último.")
	default:
		h.logger.Error("falha em feedbacks", "error", err)
		httpapi.WriteError(w, http.StatusInternalServerError, "internal", "Algo deu errado. Tente de novo em instantes.")
	}
}
