// Package maintenance apaga o que já passou do prazo de guarda (inventário LGPD em docs/lgpd).
// Roda com o papel ijs_maintenance, que só lê as datas e apaga linhas vencidas.
package maintenance

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"internaljobsite/internal/accounts"
)

// AuditRetention é o prazo de guarda da auditoria: 5 anos, o prazo de prescrição trabalhista.
const AuditRetention = "5 years"

// Result conta as linhas apagadas em cada tabela.
type Result struct {
	Sessions      int64 `json:"sessions"`
	LoginAttempts int64 `json:"loginAttempts"`
	PasswordLinks int64 `json:"passwordLinks"`
	AuditLog      int64 `json:"auditLog"`
}

// Run apaga sessões, tentativas de login e links de senha vencidos, e a auditoria com mais de 5 anos.
func Run(ctx context.Context, pool *pgxpool.Pool) (result Result, err error) {
	remove := func(name string, count *int64, sql string, args ...any) {
		if err != nil {
			return
		}
		tag, execErr := pool.Exec(ctx, sql, args...)
		if execErr != nil {
			err = fmt.Errorf("limpar %s: %w", name, execErr)
			return
		}
		*count = tag.RowsAffected()
	}
	remove("sessões", &result.Sessions, `DELETE FROM sessions
		WHERE expires_at <= now() OR last_seen_at <= now() - make_interval(secs => $1)`,
		accounts.SessionMaxIdle.Seconds())
	remove("tentativas de login", &result.LoginAttempts,
		`DELETE FROM login_attempts WHERE attempted_at <= now() - make_interval(secs => $1)`,
		accounts.AttemptWindow.Seconds())
	remove("links de senha", &result.PasswordLinks, `DELETE FROM password_links WHERE expires_at <= now()`)
	remove("auditoria", &result.AuditLog, `DELETE FROM audit_log WHERE occurred_at < now() - $1::interval`,
		AuditRetention)
	return result, err
}

// NextRun é o próximo horário da limpeza diária, às 03:00 no fuso da empresa.
func NextRun(now time.Time) time.Time {
	next := time.Date(now.Year(), now.Month(), now.Day(), 3, 0, 0, 0, now.Location())
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}
