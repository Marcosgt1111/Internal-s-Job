package accounts

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"internaljobsite/internal/store"
)

// ListAccounts devolve todas as contas com a situação do acesso, em ordem de nome.
func (s *Service) ListAccounts(ctx context.Context) ([]store.ListAccountsRow, error) {
	rows, err := s.queries.ListAccounts(ctx)
	if err != nil {
		return nil, fmt.Errorf("listar contas: %w", err)
	}
	return rows, nil
}

// CreatePasswordLink gera o link de convite (conta sem senha) ou de redefinição. O link
// anterior deixa de valer, mas a senha atual continua até a pessoa salvar a nova.
func (s *Service) CreatePasswordLink(ctx context.Context, adminID, userID int64, client Client) (PasswordLink, error) {
	if adminID == userID {
		// Uma sessão esquecida aberta permitiria trocar a senha sem saber a atual.
		return PasswordLink{}, ErrOwnAccount
	}
	link := PasswordLink{Token: newToken()}

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		access, err := q.GetAccountAccess(ctx, userID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrAccountNotFound
		}
		if err != nil {
			return err
		}
		if !access.IsActive {
			return ErrInactiveAccount
		}

		action, maxAge := "invite.created", inviteMaxAge
		if access.HasPassword {
			action, maxAge = "password_reset.created", resetMaxAge
		}
		expiresAt, err := q.SavePasswordLink(ctx, store.SavePasswordLinkParams{
			UserID: userID, TokenHash: hashToken(link.Token), MaxAgeSeconds: seconds(maxAge),
		})
		if err != nil {
			return err
		}
		link.ExpiresAt = expiresAt.Time
		return q.CreateAuditEntry(ctx, store.CreateAuditEntryParams{
			ActorUserID: pgtype.Int8{Int64: adminID, Valid: true}, Action: action,
			Entity: "user", EntityID: pgtype.Int8{Int64: userID, Valid: true}, Ip: client.IP,
		})
	})
	if err != nil {
		return PasswordLink{}, fmt.Errorf("gerar link de senha: %w", err)
	}
	return link, nil
}

// CheckPasswordLink diz de quem é o link, sem gastá-lo.
func (s *Service) CheckPasswordLink(ctx context.Context, token string) (store.GetPasswordLinkRow, error) {
	row, err := s.queries.GetPasswordLink(ctx, hashToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return store.GetPasswordLinkRow{}, ErrInvalidLink
	}
	if err != nil {
		return store.GetPasswordLinkRow{}, fmt.Errorf("buscar link de senha: %w", err)
	}
	return row, nil
}

// UsePasswordLink grava a nova senha e gasta o link. Encerra as sessões abertas da conta e
// libera o login de quem estava bloqueado por tentativas erradas.
func (s *Service) UsePasswordLink(ctx context.Context, token, password string, client Client) error {
	// Confere o link antes do hash, que custa caro: sem link válido, ninguém gasta CPU aqui.
	link, err := s.CheckPasswordLink(ctx, token)
	if err != nil {
		return err
	}
	hash, err := HashPassword(ctx, password)
	if err != nil {
		return err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		userID, err := q.UsePasswordLink(ctx, hashToken(token))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidLink // usado ou trocado enquanto o hash era calculado
		}
		if err != nil {
			return err
		}
		if err := q.SetPassword(ctx, store.SetPasswordParams{ID: userID, PasswordHash: hash}); err != nil {
			return err
		}
		if err := q.DeleteUserSessions(ctx, userID); err != nil {
			return err
		}
		accountHash := sha256.Sum256([]byte(link.Email))
		if err := q.ClearAccountLoginAttempts(ctx, accountHash[:]); err != nil {
			return err
		}
		return audit(ctx, q, "password.set", userID, client)
	})
	if err != nil {
		return fmt.Errorf("salvar senha: %w", err)
	}
	return nil
}

// newToken devolve 260 bits aleatórios, em letras e números.
func newToken() string {
	return rand.Text() + rand.Text()
}
