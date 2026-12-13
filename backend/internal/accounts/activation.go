package accounts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"internaljobsite/internal/platform/httpapi"
	"internaljobsite/internal/store"
)

// Deactivate tira o acesso da pessoa: encerra as sessões, cancela o link de senha e deixa sem
// líder os times que ela liderava. Se a conta já estava desativada, não faz nada.
//
// Sempre sobra um administrador ativo: ninguém desativa a própria conta, e quem desativa
// precisa continuar ativo depois de travar a lista de administradores.
func (s *Service) Deactivate(ctx context.Context, adminID, userID int64, client Client) error {
	if adminID == userID {
		return ErrOwnAccount
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		admins, err := q.LockActiveAdmins(ctx)
		if err != nil {
			return err
		}
		if !slices.Contains(admins, adminID) {
			return ErrNoSession // outro administrador desativou esta conta no mesmo instante
		}
		changed, err := setActive(ctx, q, userID, false)
		if err != nil || !changed {
			return err
		}
		teams, err := q.ReleaseTeamsLedByUser(ctx, userID)
		if err != nil {
			return err
		}
		details, err := json.Marshal(map[string][]int64{"teamsWithoutLeader": teams})
		if err != nil {
			return err
		}
		return auditActivation(ctx, q, "account.deactivated", adminID, userID, client, details)
	})
	if err != nil {
		return fmt.Errorf("desativar conta: %w", err)
	}
	return nil
}

// Reactivate devolve o acesso com a senha que a pessoa já tinha. A liderança de times não volta.
func (s *Service) Reactivate(ctx context.Context, adminID, userID int64, client Client) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		changed, err := setActive(ctx, q, userID, true)
		if err != nil || !changed {
			return err
		}
		return auditActivation(ctx, q, "account.reactivated", adminID, userID, client, nil)
	})
	if err != nil {
		return fmt.Errorf("reativar conta: %w", err)
	}
	return nil
}

// setActive apaga sessões e link também ao reativar: um login ou convite feito no mesmo
// instante da desativação voltaria a valer.
func setActive(ctx context.Context, q *store.Queries, userID int64, active bool) (changed bool, err error) {
	rows, err := q.SetUserActive(ctx, store.SetUserActiveParams{ID: userID, IsActive: active})
	if err != nil {
		return false, err
	}
	if rows == 0 {
		_, err := q.GetAccountAccess(ctx, userID)
		if errors.Is(err, pgx.ErrNoRows) {
			return false, ErrAccountNotFound
		}
		return false, err
	}
	if err := q.DeleteUserSessions(ctx, userID); err != nil {
		return false, err
	}
	return true, q.DeletePasswordLink(ctx, userID)
}

func auditActivation(
	ctx context.Context, q *store.Queries, action string, adminID, userID int64, client Client, details []byte,
) error {
	return q.CreateAuditEntry(ctx, store.CreateAuditEntryParams{
		ActorUserID: pgtype.Int8{Int64: adminID, Valid: true}, Action: action, Entity: "user",
		EntityID: pgtype.Int8{Int64: userID, Valid: true}, Ip: client.IP, Details: details,
	})
}

func (h *Handler) deactivate(w http.ResponseWriter, r *http.Request) {
	h.changeActivation(w, r, h.service.Deactivate)
}

func (h *Handler) reactivate(w http.ResponseWriter, r *http.Request) {
	h.changeActivation(w, r, h.service.Reactivate)
}

func (h *Handler) changeActivation(
	w http.ResponseWriter, r *http.Request,
	change func(ctx context.Context, adminID, userID int64, client Client) error,
) {
	admin, _ := FromContext(r.Context())
	userID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeAccountNotFound(w)
		return
	}
	err = change(r.Context(), admin.UserID, userID, h.Client(r))
	switch {
	case errors.Is(err, ErrAccountNotFound):
		writeAccountNotFound(w)
	case errors.Is(err, ErrOwnAccount):
		httpapi.WriteError(w, http.StatusConflict, "own_account",
			"Peça a outro administrador para desativar a sua conta.")
	case errors.Is(err, ErrNoSession):
		writeNoSession(w)
	case err != nil:
		h.internalError(w, "ativar ou desativar conta", err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
