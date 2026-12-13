package accounts

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"internaljobsite/internal/store"
)

type Service struct {
	pool    *pgxpool.Pool
	queries *store.Queries
	// decoyHash é verificado quando a conta não existe, para a resposta levar o mesmo tempo.
	decoyHash string
}

func NewService(pool *pgxpool.Pool) (*Service, error) {
	decoy, err := HashPassword(context.Background(), rand.Text())
	if err != nil {
		return nil, fmt.Errorf("preparar login: %w", err)
	}
	return &Service{pool: pool, queries: store.New(pool), decoyHash: decoy}, nil
}

// Login confere a senha e devolve o token da nova sessão. previousToken é a sessão que o
// navegador já tinha, se houver: ela é encerrada.
func (s *Service) Login(ctx context.Context, email, password, previousToken string, client Client) (string, error) {
	email = NormalizeEmail(email)
	if strings.ContainsRune(email, 0) || len(password) > maxPasswordBytes {
		return "", ErrInvalidCredentials // não pode existir: nem consulta o banco
	}
	accountHash := sha256.Sum256([]byte(email))
	if err := s.reserveAttempt(ctx, accountHash[:], client); err != nil {
		return "", err
	}

	user, err := s.queries.GetLoginUser(ctx, email)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("buscar usuário: %w", err)
	}
	found := err == nil
	canLogIn := found && user.IsActive && user.PasswordHash.Valid

	hash := s.decoyHash
	if canLogIn {
		hash = user.PasswordHash.String
	}
	matches, err := verifyPassword(ctx, password, hash)
	if err != nil {
		return "", fmt.Errorf("verificar senha: %w", err)
	}
	if canLogIn && matches {
		return s.startSession(ctx, user.ID, accountHash[:], previousToken, client)
	}

	// Sem autor: ninguém provou ser o dono da conta.
	err = s.queries.CreateAuditEntry(ctx, store.CreateAuditEntryParams{
		Action: "login.failed", Entity: "user",
		EntityID: pgtype.Int8{Int64: user.ID, Valid: found}, Ip: client.IP,
	})
	if err != nil {
		return "", fmt.Errorf("auditar login: %w", err)
	}
	return "", ErrInvalidCredentials
}

// reserveAttempt grava a tentativa antes de conferir a senha: assim várias requisições ao
// mesmo tempo também contam. O login certo apaga as tentativas desta conta e endereço.
func (s *Service) reserveAttempt(ctx context.Context, accountHash []byte, client Client) error {
	window := seconds(attemptWindow)
	if err := s.queries.DeleteOldLoginAttempts(ctx, window); err != nil {
		return fmt.Errorf("limpar tentativas: %w", err)
	}
	id, err := s.queries.CreateLoginAttempt(ctx, store.CreateLoginAttemptParams{
		AccountHash: accountHash, Ip: client.IP,
	})
	if err != nil {
		return fmt.Errorf("gravar tentativa: %w", err)
	}
	count, err := s.queries.CountLoginAttempts(ctx, store.CountLoginAttemptsParams{
		AccountHash: accountHash, Ip: client.IP, WindowSeconds: window,
	})
	if err != nil {
		return fmt.Errorf("contar tentativas: %w", err)
	}
	if count.ByAccountAndIp <= maxByAccountAndIP && count.ByAccount <= maxByAccount && count.ByIp <= maxByIP {
		return nil
	}
	// A tentativa recusada não conta: insistir não prolonga o bloqueio.
	if err := s.queries.DeleteLoginAttempt(ctx, id); err != nil {
		return fmt.Errorf("descartar tentativa: %w", err)
	}
	return ErrTooManyAttempts
}

func (s *Service) startSession(
	ctx context.Context, userID int64, accountHash []byte, previousToken string, client Client,
) (string, error) {
	token := newToken()

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		if err := q.DeleteExpiredSessions(ctx, seconds(sessionMaxIdle)); err != nil {
			return err
		}
		if previousToken != "" {
			_, err := q.DeleteSession(ctx, hashToken(previousToken))
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		err := q.ClearLoginAttempts(ctx, store.ClearLoginAttemptsParams{AccountHash: accountHash, Ip: client.IP})
		if err != nil {
			return err
		}
		err = q.CreateSession(ctx, store.CreateSessionParams{
			TokenHash: hashToken(token), UserID: userID, MaxAgeSeconds: seconds(sessionMaxAge),
			Ip: client.IP, UserAgent: cleanUserAgent(client.UserAgent),
		})
		if err != nil {
			return err
		}
		return audit(ctx, q, "login.succeeded", userID, client)
	})
	if err != nil {
		return "", fmt.Errorf("criar sessão: %w", err)
	}
	return token, nil
}

// Authenticate devolve a pessoa dona da sessão e renova o prazo de inatividade.
func (s *Service) Authenticate(ctx context.Context, token string) (Account, error) {
	if token == "" {
		return Account{}, ErrNoSession
	}
	tokenHash := hashToken(token)
	row, err := s.queries.GetSessionAccount(ctx, store.GetSessionAccountParams{
		TokenHash: tokenHash, IdleSeconds: seconds(sessionMaxIdle),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrNoSession
	}
	if err != nil {
		return Account{}, fmt.Errorf("buscar sessão: %w", err)
	}
	if err := s.queries.TouchSession(ctx, tokenHash); err != nil {
		return Account{}, fmt.Errorf("renovar sessão: %w", err)
	}

	account := Account{
		UserID: row.UserID, Name: row.Name, Email: row.Email, Role: row.Role, IsLeader: row.IsLeader,
	}
	if row.EmployeeID.Valid {
		account.EmployeeID = &row.EmployeeID.Int64
	}
	return account, nil
}

// Logout encerra a sessão no servidor. Sem sessão, não faz nada.
func (s *Service) Logout(ctx context.Context, token string, client Client) error {
	if token == "" {
		return nil
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		userID, err := q.DeleteSession(ctx, hashToken(token))
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		return audit(ctx, q, "logout", userID, client)
	})
}

// SaveAdmin cria um administrador ou dá esse papel a um usuário existente. Só troca uma senha
// que já existe com resetPassword. Sempre encerra as
// sessões abertas da conta e cancela o link de senha pendente.
func (s *Service) SaveAdmin(ctx context.Context, email, name, password string, resetPassword bool) error {
	email, name = NormalizeEmail(email), strings.TrimSpace(name)
	if !strings.Contains(email, "@") || name == "" {
		return errors.New("informe um e-mail válido e o nome")
	}
	hash, err := HashPassword(ctx, password)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		user, err := q.GetLoginUser(ctx, email)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if user.PasswordHash.Valid && !resetPassword {
			return ErrAdminHasPassword
		}
		id, err := q.UpsertAdmin(ctx, store.UpsertAdminParams{Email: email, Name: name, PasswordHash: hash})
		if err != nil {
			return err
		}
		if err := q.DeleteUserSessions(ctx, id); err != nil {
			return err
		}
		// Um link ainda pendente trocaria a senha que acabou de ser definida.
		if err := q.DeletePasswordLink(ctx, id); err != nil {
			return err
		}
		// Sem autor: o comando roda no servidor, fora de uma sessão.
		return q.CreateAuditEntry(ctx, store.CreateAuditEntryParams{
			Action: "admin.saved", Entity: "user", EntityID: pgtype.Int8{Int64: id, Valid: true},
		})
	})
}

// audit registra algo que a própria pessoa fez com a conta dela.
func audit(ctx context.Context, q *store.Queries, action string, userID int64, client Client) error {
	id := pgtype.Int8{Int64: userID, Valid: true}
	return q.CreateAuditEntry(ctx, store.CreateAuditEntryParams{
		ActorUserID: id, Action: action, Entity: "user", EntityID: id, Ip: client.IP,
	})
}

// NormalizeEmail devolve o e-mail no formato guardado no banco.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// hashToken: o token é longo e aleatório, então um SHA-256 simples basta.
func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// cleanUserAgent corta o texto e remove o que o PostgreSQL não aceita.
func cleanUserAgent(value string) string {
	if len(value) > maxUserAgentBytes {
		value = value[:maxUserAgentBytes]
	}
	return strings.ReplaceAll(strings.ToValidUTF8(value, ""), "\x00", "")
}

func seconds(d time.Duration) int32 {
	return int32(d / time.Second) // #nosec G115 -- só recebe as constantes de types.go
}
