package integration

import (
	"context"
	"testing"

	"internaljobsite/internal/maintenance"
)

// A data de desativação acompanha a conta: nasce ao desativar, some ao reativar e não muda à toa.
func TestDeactivationDateFollowsTheAccount(t *testing.T) {
	reset(t)
	exec(t, `INSERT INTO users (email) VALUES ('ana@empresa.example')`)
	exec(t, `INSERT INTO users (email, is_active) VALUES ('bia@empresa.example', false)`)
	if count(t, `SELECT count(*) FROM users WHERE deactivated_at IS NOT NULL`) != 1 {
		t.Fatal("conta criada desativada sem data")
	}

	exec(t, `UPDATE users SET is_active = false WHERE email = 'ana@empresa.example'`)
	exec(t, `UPDATE users SET deactivated_at = now() - interval '3 years' WHERE email = 'ana@empresa.example'`)
	exec(t, `UPDATE users SET name = 'Ana' WHERE email = 'ana@empresa.example'`)
	if count(t, `SELECT count(*) FROM users WHERE deactivated_at > now() - interval '1 day'
		AND email = 'ana@empresa.example'`) != 1 {
		t.Error("a data de desativação foi trocada sem reativar")
	}

	exec(t, `UPDATE users SET is_active = true WHERE email = 'ana@empresa.example'`)
	if count(t, `SELECT count(*) FROM users WHERE deactivated_at IS NULL AND is_active`) != 1 {
		t.Error("reativar não limpou a data de desativação")
	}
}

func TestMaintenanceRemovesOnlyWhatExpired(t *testing.T) {
	reset(t)
	exec(t, `INSERT INTO users (email) VALUES ('ana@empresa.example')`)
	exec(t, `INSERT INTO sessions (token_hash, user_id, created_at, last_seen_at, expires_at) VALUES
		(sha256('\x01'), 1, now() - interval '9 hours', now() - interval '9 hours', now() - interval '1 hour'),
		(sha256('\x02'), 1, now() - interval '2 hours', now() - interval '1 hour', now() + interval '6 hours'),
		(sha256('\x03'), 1, now(), now(), now() + interval '8 hours')`)
	exec(t, `INSERT INTO login_attempts (account_hash, attempted_at) VALUES
		(sha256('\x01'), now() - interval '1 hour'), (sha256('\x02'), now())`)
	exec(t, `INSERT INTO password_links (user_id, token_hash, expires_at) VALUES (1, sha256('\x01'), now() - interval '1 minute')`)
	exec(t, `INSERT INTO audit_log (action, occurred_at) VALUES
		('antiga', now() - interval '5 years 1 day'), ('recente', now() - interval '4 years 360 days')`)

	result, err := maintenance.Run(context.Background(), pool)
	if err != nil {
		t.Fatal(err)
	}
	want := maintenance.Result{Sessions: 2, LoginAttempts: 1, PasswordLinks: 1, AuditLog: 1}
	if result != want {
		t.Errorf("apagou %+v, esperava %+v", result, want)
	}
	if count(t, `SELECT count(*) FROM audit_log WHERE action = 'recente'`) != 1 {
		t.Error("apagou auditoria dentro do prazo")
	}
}
