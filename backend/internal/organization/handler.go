package organization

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
	mux.Handle("GET /api/organization", h.auth.RequireManager(http.HandlerFunc(h.overview)))

	admin := func(pattern string, handler http.HandlerFunc) { mux.Handle(pattern, h.auth.RequireAdmin(handler)) }
	admin("POST /api/departments", createWith(h, "department", h.service.createDepartment))
	admin("PUT /api/departments/{id}", updateWith(h, "department", h.service.renameDepartment))
	admin("DELETE /api/departments/{id}", h.deleteWith("department", h.service.deleteDepartment))
	admin("POST /api/teams", createWith(h, "team", h.service.createTeam))
	admin("PUT /api/teams/{id}", updateWith(h, "team", h.service.updateTeam))
	admin("DELETE /api/teams/{id}", h.deleteWith("team", h.service.deleteTeam))
	admin("POST /api/positions", createWith(h, "position", h.service.createPosition))
	admin("PUT /api/positions/{id}/salary", updateWith(h, "position", h.service.changeSalary))
	admin("DELETE /api/positions/{id}", h.deleteWith("position", h.service.deletePosition))
}

func (h *Handler) overview(w http.ResponseWriter, r *http.Request) {
	account, _ := accounts.FromContext(r.Context())
	result, err := h.service.overview(r.Context(), account.Viewer())
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, result)
}

func createWith[T any](
	h *Handler, entity string, create func(context.Context, change, T) (int64, error),
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body T
		if !httpapi.DecodeJSON(w, r, &body) {
			return
		}
		id, err := create(r.Context(), h.changeBy(r, entity), body)
		if err != nil {
			h.writeError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusCreated, createdResponse{ID: id})
	}
}

func updateWith[T any](
	h *Handler, entity string, update func(context.Context, change, int64, T) error,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body T
		if !httpapi.DecodeJSON(w, r, &body) {
			return
		}
		h.answer(w, r, func(id int64) error { return update(r.Context(), h.changeBy(r, entity), id, body) })
	}
}

func (h *Handler) deleteWith(entity string, remove func(context.Context, change, int64) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h.answer(w, r, func(id int64) error { return remove(r.Context(), h.changeBy(r, entity), id) })
	}
}

// answer lê o id do endereço, aplica a mudança e responde sem corpo.
func (h *Handler) answer(w http.ResponseWriter, r *http.Request, apply func(id int64) error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		err = ErrNotFound
	} else {
		err = apply(id)
	}
	if err != nil {
		h.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) changeBy(r *http.Request, entity string) change {
	admin, _ := accounts.FromContext(r.Context())
	return change{adminID: admin.UserID, client: h.auth.Client(r), entity: entity}
}

// writeError responde os erros que a pessoa pode resolver. Os demais vão para o log.
func (h *Handler) writeError(w http.ResponseWriter, err error) {
	var field *httpapi.FieldError
	if errors.As(err, &field) {
		httpapi.WriteError(w, http.StatusUnprocessableEntity, field.Code, field.Message)
		return
	}
	for _, known := range []struct {
		err           error
		status        int
		code, message string
	}{
		{ErrNotFound, http.StatusNotFound, "not_found", "Este item não existe mais."},
		{ErrStale, http.StatusConflict, "stale",
			"Outra pessoa alterou este item enquanto ele estava aberto. Nada foi salvo."},
		{ErrNameTaken, http.StatusConflict, "name_taken", "Este nome já existe."},
		{ErrPositionTaken, http.StatusConflict, "position_taken", "Este cargo já tem este nível."},
		{ErrUnknownOption, http.StatusUnprocessableEntity, "unknown_option",
			"O departamento ou a pessoa escolhida não existe mais. Recarregue a página."},
		{ErrDepartmentInUse, http.StatusConflict, "in_use",
			"Este departamento ainda tem times. Mude-os de departamento ou exclua-os primeiro."},
		{ErrTeamInUse, http.StatusConflict, "in_use",
			"Este time ainda tem pessoas, contando as contas desativadas. Mude-as de time primeiro."},
		{ErrPositionInUse, http.StatusConflict, "in_use",
			"Este cargo já foi usado por alguém, no cadastro atual ou em uma promoção, e precisa continuar na trajetória."},
	} {
		if errors.Is(err, known.err) {
			httpapi.WriteError(w, known.status, known.code, known.message)
			return
		}
	}
	h.logger.Error("falha em organização", "error", err)
	httpapi.WriteError(w, http.StatusInternalServerError, "internal", "Algo deu errado. Tente de novo em instantes.")
}
