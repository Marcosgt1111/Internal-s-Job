package accounts

import (
	"errors"
	"net/http"
	"strconv"

	"internaljobsite/internal/platform/httpapi"
)

func (h *Handler) listAccounts(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.ListAccounts(r.Context())
	if err != nil {
		h.internalError(w, "listar contas", err)
		return
	}
	list := make([]accountResponse, len(rows))
	for i, row := range rows {
		list[i] = accountResponse{
			ID: row.ID, Name: row.Name, Email: row.Email, Role: row.Role,
			IsActive: row.IsActive, HasPassword: row.HasPassword, LeadsTeams: row.LeadsTeams,
		}
		if row.LinkExpiresAt.Valid {
			list[i].LinkExpiresAt = &row.LinkExpiresAt.Time
		}
	}
	httpapi.WriteJSON(w, http.StatusOK, list)
}

func (h *Handler) createPasswordLink(w http.ResponseWriter, r *http.Request) {
	admin, _ := FromContext(r.Context())
	userID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeAccountNotFound(w)
		return
	}

	link, err := h.service.CreatePasswordLink(r.Context(), admin.UserID, userID, h.Client(r))
	switch {
	case errors.Is(err, ErrAccountNotFound):
		writeAccountNotFound(w)
	case errors.Is(err, ErrOwnAccount):
		httpapi.WriteError(w, http.StatusConflict, "own_account", "Peça a outro administrador um link para a sua conta.")
	case errors.Is(err, ErrInactiveAccount):
		httpapi.WriteError(w, http.StatusConflict, "inactive_account", "Esta conta está desativada.")
	case err != nil:
		h.internalError(w, "gerar link de senha", err)
	default:
		// O token vai depois do #: o navegador não envia essa parte ao servidor, e ela não para nos logs.
		link.URL = h.publicURL + "/senha#" + link.Token
		httpapi.WriteJSON(w, http.StatusCreated, link)
	}
}

// checkPasswordLink usa POST para o token ir no corpo: em endereços, ele pararia nos logs.
func (h *Handler) checkPasswordLink(w http.ResponseWriter, r *http.Request) {
	var body checkLinkRequest
	if !httpapi.DecodeJSON(w, r, &body) {
		return
	}
	link, err := h.service.CheckPasswordLink(r.Context(), body.Token)
	switch {
	case errors.Is(err, ErrInvalidLink):
		writeInvalidLink(w)
	case err != nil:
		h.internalError(w, "conferir link de senha", err)
	default:
		httpapi.WriteJSON(w, http.StatusOK, checkLinkResponse{
			Name: link.Name, Email: link.Email, IsInvite: !link.HasPassword,
		})
	}
}

func (h *Handler) setPassword(w http.ResponseWriter, r *http.Request) {
	var body setPasswordRequest
	if !httpapi.DecodeJSON(w, r, &body) {
		return
	}
	err := h.service.UsePasswordLink(r.Context(), body.Token, body.Password, h.Client(r))
	switch {
	case errors.Is(err, ErrInvalidLink):
		writeInvalidLink(w)
	case errors.Is(err, ErrWeakPassword):
		httpapi.WriteError(w, http.StatusUnprocessableEntity, "weak_password",
			"A senha precisa ter 12 caracteres ou mais e não pode ser longa demais.")
	case err != nil:
		h.internalError(w, "salvar senha", err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func writeAccountNotFound(w http.ResponseWriter) {
	httpapi.WriteError(w, http.StatusNotFound, "account_not_found", "Conta não encontrada.")
}

func writeInvalidLink(w http.ResponseWriter) {
	httpapi.WriteError(w, http.StatusGone, "invalid_link",
		"Este link não vale mais. Ele pode ter vencido, já ter sido usado ou ter sido trocado por outro.")
}
