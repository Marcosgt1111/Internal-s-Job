package integration

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
)

func changeAccount(handler http.Handler, cookie *http.Cookie, userID any, action string) *http.Response {
	return call(handler, http.MethodPost, fmt.Sprintf("/api/accounts/%v/%s", userID, action), "10.0.0.1", cookie, nil)
}

func TestDeactivateAndReactivate(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	adminID, admin := loggedInAdmin(t, handler)
	employeeID, userID, cookie := loggedIn(t, handler, "lider@empresa.example")
	teamID := newTeam(t, "Plataforma", employeeID)
	token, _ := newLink(t, handler, admin, userID)

	requireStatus(t, changeAccount(handler, admin, userID, "deactivate"), http.StatusNoContent)
	if status := sessionStatus(handler, cookie); status != http.StatusUnauthorized {
		t.Fatalf("sessão de conta desativada: %d", status)
	}
	requireStatus(t, checkLink(handler, token), http.StatusGone)
	requireStatus(t, login(handler, "lider@empresa.example", testPassword, "10.0.0.1"), http.StatusUnauthorized)
	for what, sql := range map[string]string{
		"sessões":         `SELECT count(*) FROM sessions WHERE user_id = $1`,
		"links":           `SELECT count(*) FROM password_links WHERE user_id = $1`,
		"times liderados": `SELECT count(*) FROM teams t JOIN employees e ON e.id = t.leader_id WHERE e.user_id = $1`,
	} {
		if n := count(t, sql, userID); n != 0 {
			t.Errorf("%s restantes: %d", what, n)
		}
	}
	if n := count(t, `SELECT count(*) FROM audit_log WHERE action = 'account.deactivated'
		AND actor_user_id = $1 AND entity = 'user' AND entity_id = $2 AND host(ip) = '10.0.0.1'
		AND details = jsonb_build_object('teamsWithoutLeader', jsonb_build_array($3::bigint))`,
		adminID, userID, teamID); n != 1 {
		t.Error("a desativação não foi auditada com o time que ficou sem líder")
	}

	// Uma sessão criada no mesmo instante da desativação não pode voltar a valer.
	exec(t, `INSERT INTO sessions (token_hash, user_id, expires_at)
		VALUES (sha256('x'), $1, now() + interval '1 hour')`, userID)
	requireStatus(t, changeAccount(handler, admin, userID, "reactivate"), http.StatusNoContent)
	if n := count(t, `SELECT count(*) FROM sessions WHERE user_id = $1`, userID); n != 0 {
		t.Error("a reativação deveria apagar sessões antigas")
	}
	requireStatus(t, login(handler, "lider@empresa.example", testPassword, "10.0.0.1"), http.StatusOK)
	if n := count(t, `SELECT count(*) FROM teams WHERE leader_id IS NOT NULL`); n != 0 {
		t.Error("a liderança não deveria voltar sozinha")
	}

	// Repetir não muda nada nem enche a auditoria.
	requireStatus(t, changeAccount(handler, admin, userID, "reactivate"), http.StatusNoContent)
	if n := count(t, `SELECT count(*) FROM audit_log WHERE action = 'account.reactivated'`); n != 1 {
		t.Errorf("%d registros de reativação, esperado 1", n)
	}
}

func TestActivationIsRefused(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	adminID, admin := loggedInAdmin(t, handler)
	leaderID, _, leader := loggedIn(t, handler, "lider@empresa.example")
	newTeam(t, "Plataforma", leaderID)
	_, target := newEmployee(t, "pessoa@empresa.example")

	for _, action := range []string{"deactivate", "reactivate"} {
		requireStatus(t, changeAccount(handler, nil, target, action), http.StatusUnauthorized)
		requireStatus(t, changeAccount(handler, leader, target, action), http.StatusForbidden)
		requireStatus(t, changeAccount(handler, admin, 9999, action), http.StatusNotFound)
		requireStatus(t, changeAccount(handler, admin, "abc", action), http.StatusNotFound)
	}
	requireStatus(t, changeAccount(handler, admin, adminID, "deactivate"), http.StatusConflict)
	if n := count(t, `SELECT count(*) FROM users WHERE NOT is_active`); n != 0 {
		t.Fatalf("%d contas desativadas, esperado nenhuma", n)
	}
}

// Dois administradores que se desativam ao mesmo tempo não podem deixar o sistema sem nenhum.
func TestOneAdminAlwaysRemains(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	firstID, first := loggedInAdmin(t, handler)
	secondID := newAdmin(t, "outro@empresa.example")
	setPassword(t, secondID)
	res := login(handler, "outro@empresa.example", testPassword, "10.0.0.1")
	requireStatus(t, res, http.StatusOK)
	second := cookieOf(t, res)

	for range 30 {
		var wg sync.WaitGroup
		wg.Go(func() { changeAccount(handler, first, secondID, "deactivate") })
		wg.Go(func() { changeAccount(handler, second, firstID, "deactivate") })
		wg.Wait()
		if n := count(t, `SELECT count(*) FROM users WHERE role = 'admin' AND is_active`); n != 1 {
			t.Fatalf("%d administradores ativos, esperado 1", n)
		}
		exec(t, `UPDATE users SET is_active = true`)
		first = cookieOf(t, login(handler, "admin@empresa.example", testPassword, "10.0.0.1"))
		second = cookieOf(t, login(handler, "outro@empresa.example", testPassword, "10.0.0.1"))
	}
}
