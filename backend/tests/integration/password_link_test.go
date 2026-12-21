package integration

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"
)

// loggedInAdmin cria um administrador sem cadastro de colaborador e devolve a sessão dele.
func loggedInAdmin(t *testing.T, handler http.Handler) (userID int64, cookie *http.Cookie) {
	t.Helper()
	userID = newAdmin(t, "admin@empresa.example")
	setPassword(t, userID)
	res := login(handler, "admin@empresa.example", testPassword, "10.0.0.1")
	requireStatus(t, res, http.StatusOK)
	return userID, cookieOf(t, res)
}

func requestLink(handler http.Handler, cookie *http.Cookie, userID any) *http.Response {
	return call(handler, http.MethodPost, fmt.Sprintf("/api/accounts/%v/password-link", userID), "10.0.0.1", cookie, nil)
}

func newLink(t *testing.T, handler http.Handler, cookie *http.Cookie, userID int64) (token string, expiresAt time.Time) {
	t.Helper()
	res := requestLink(handler, cookie, userID)
	requireStatus(t, res, http.StatusCreated)
	var link struct {
		Token, URL string
		ExpiresAt  time.Time
	}
	decode(t, res, &link)
	// O link vem do APP_PUBLIC_URL configurado, nunca do Host do pedido (aqui, example.com).
	if link.URL != "https://rh.marking.test/senha#"+link.Token {
		t.Fatalf("link montado com outro endereço: %q", link.URL)
	}
	return link.Token, link.ExpiresAt
}

func checkLink(handler http.Handler, token string) *http.Response {
	return call(handler, http.MethodPost, "/api/auth/password-link/check", "10.0.0.5", nil, map[string]string{"token": token})
}

func useLink(handler http.Handler, token, password string) *http.Response {
	return call(handler, http.MethodPost, "/api/auth/password", "10.0.0.5", nil,
		map[string]string{"token": token, "password": password})
}

func decode(t *testing.T, res *http.Response, target any) {
	t.Helper()
	if err := json.NewDecoder(res.Body).Decode(target); err != nil {
		t.Fatal(err)
	}
}

func requireExpiry(t *testing.T, got time.Time, want time.Duration) {
	t.Helper()
	if left := time.Until(got); left < want-time.Minute || left > want+time.Minute {
		t.Fatalf("link vale por %v, esperado %v", left, want)
	}
}

func TestInviteCreatesThePasswordOnce(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	adminID, admin := loggedInAdmin(t, handler)
	_, userID := newEmployee(t, "nova@empresa.example")

	token, expiresAt := newLink(t, handler, admin, userID)
	requireExpiry(t, expiresAt, 72*time.Hour)

	// Abrir o link várias vezes não o gasta, nem uma senha recusada.
	for range 2 {
		res := checkLink(handler, token)
		requireStatus(t, res, http.StatusOK)
		var got struct {
			Name, Email string
			IsInvite    bool
		}
		decode(t, res, &got)
		if got.Email != "nova@empresa.example" || got.Name == "" || !got.IsInvite {
			t.Fatalf("link = %+v", got)
		}
	}
	requireStatus(t, useLink(handler, token, "curta"), http.StatusUnprocessableEntity)

	password := rand.Text()
	requireStatus(t, useLink(handler, token, password), http.StatusNoContent)
	requireStatus(t, login(handler, "nova@empresa.example", password, "10.0.0.5"), http.StatusOK)

	requireStatus(t, checkLink(handler, token), http.StatusGone)
	requireStatus(t, useLink(handler, token, rand.Text()), http.StatusGone)

	if n := count(t, `SELECT count(*) FROM audit_log WHERE action = 'invite.created'
		AND actor_user_id = $1 AND entity_id = $2 AND ip = '10.0.0.1'`, adminID, userID); n != 1 {
		t.Fatalf("auditoria do convite com %d registros", n)
	}
	if n := count(t, `SELECT count(*) FROM audit_log WHERE action = 'password.set'
		AND actor_user_id = $1 AND ip = '10.0.0.5'`, userID); n != 1 {
		t.Fatalf("auditoria da senha com %d registros", n)
	}
	if n := count(t, `SELECT count(*) FROM audit_log a WHERE strpos(a::text, $1) > 0`, token); n != 0 {
		t.Fatal("o token não pode aparecer na auditoria")
	}
}

func TestResetKeepsOldPasswordUntilUsed(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, admin := loggedInAdmin(t, handler)
	_, userID, session := loggedIn(t, handler, "pessoa@empresa.example")

	token, expiresAt := newLink(t, handler, admin, userID)
	requireExpiry(t, expiresAt, 24*time.Hour)
	if status := sessionStatus(handler, session); status != http.StatusOK {
		t.Fatalf("gerar o link não deveria encerrar a sessão: %d", status)
	}
	requireStatus(t, login(handler, "pessoa@empresa.example", testPassword, "10.0.0.1"), http.StatusOK)

	// Quem errou a senha até ser bloqueado consegue entrar logo depois de redefinir.
	for range 5 {
		login(handler, "pessoa@empresa.example", "senha errada de teste", "10.0.0.5")
	}
	requireStatus(t, login(handler, "pessoa@empresa.example", testPassword, "10.0.0.5"), http.StatusTooManyRequests)

	password := rand.Text()
	requireStatus(t, useLink(handler, token, password), http.StatusNoContent)
	if status := sessionStatus(handler, session); status != http.StatusUnauthorized {
		t.Fatalf("a sessão antiga deveria acabar: %d", status)
	}
	if status := sessionStatus(handler, admin); status != http.StatusOK {
		t.Fatalf("a sessão do administrador deveria continuar: %d", status)
	}
	requireStatus(t, login(handler, "pessoa@empresa.example", password, "10.0.0.5"), http.StatusOK)
	requireStatus(t, login(handler, "pessoa@empresa.example", testPassword, "10.0.0.5"), http.StatusUnauthorized)
}

func TestConcurrentUsesOfTheSameLink(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, admin := loggedInAdmin(t, handler)
	_, userID := newEmployee(t, "nova@empresa.example")
	token, _ := newLink(t, handler, admin, userID)

	var wg sync.WaitGroup
	statuses := make(chan int, 10)
	for range 10 {
		wg.Go(func() { statuses <- useLink(handler, token, rand.Text()).StatusCode })
	}
	wg.Wait()
	close(statuses)
	saved := 0
	for status := range statuses {
		if status == http.StatusNoContent {
			saved++
		} else if status != http.StatusGone {
			t.Fatalf("status inesperado: %d", status)
		}
	}
	if saved != 1 {
		t.Fatalf("o link foi usado %d vezes", saved)
	}
}

func TestLinkStopsWorking(t *testing.T) {
	cases := map[string]string{
		"vencido":            `UPDATE password_links SET expires_at = now() - interval '1 second'`,
		"usuário desativado": `UPDATE users SET is_active = false WHERE role = 'employee'`,
	}
	for name, sql := range cases {
		t.Run(name, func(t *testing.T) {
			reset(t)
			_, handler := newAccounts(t)
			_, admin := loggedInAdmin(t, handler)
			_, userID := newEmployee(t, "nova@empresa.example")
			token, _ := newLink(t, handler, admin, userID)
			exec(t, sql)
			requireStatus(t, checkLink(handler, token), http.StatusGone)
			requireStatus(t, useLink(handler, token, rand.Text()), http.StatusGone)
		})
	}

	t.Run("trocado por outro", func(t *testing.T) {
		reset(t)
		_, handler := newAccounts(t)
		_, admin := loggedInAdmin(t, handler)
		_, userID := newEmployee(t, "nova@empresa.example")
		old, _ := newLink(t, handler, admin, userID)
		current, _ := newLink(t, handler, admin, userID)
		requireStatus(t, checkLink(handler, old), http.StatusGone)
		requireStatus(t, checkLink(handler, current), http.StatusOK)
	})

	t.Run("senha definida pelo create-admin", func(t *testing.T) {
		reset(t)
		service, handler := newAccounts(t)
		_, admin := loggedInAdmin(t, handler)
		token, _ := newLink(t, handler, admin, newAdmin(t, "outro@empresa.example"))
		if err := service.SaveAdmin(context.Background(), "outro@empresa.example", "Outro", rand.Text(), false); err != nil {
			t.Fatal(err)
		}
		requireStatus(t, checkLink(handler, token), http.StatusGone)
	})

	t.Run("inexistente", func(t *testing.T) {
		reset(t)
		_, handler := newAccounts(t)
		for _, token := range []string{"", "x", "nulo\x00"} {
			requireStatus(t, checkLink(handler, token), http.StatusGone)
			requireStatus(t, useLink(handler, token, rand.Text()), http.StatusGone)
		}
	})
}

func TestOnlyAdminsManageAccess(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	adminID, admin := loggedInAdmin(t, handler)
	leaderID, _, leader := loggedIn(t, handler, "lider@empresa.example")
	exec(t, `WITH d AS (INSERT INTO departments (name) VALUES ('Eng') RETURNING id)
		INSERT INTO teams (department_id, name, leader_id) SELECT id, 'Plataforma', $1 FROM d`, leaderID)
	_, employeeUser, employee := loggedIn(t, handler, "pessoa@empresa.example")

	for name, tc := range map[string]struct {
		cookie *http.Cookie
		want   int
	}{
		"sem sessão":  {nil, http.StatusUnauthorized},
		"líder":       {leader, http.StatusForbidden},
		"colaborador": {employee, http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			requireStatus(t, call(handler, http.MethodGet, "/api/accounts", "10.0.0.1", tc.cookie, nil), tc.want)
			requireStatus(t, requestLink(handler, tc.cookie, employeeUser), tc.want)
		})
	}

	requireStatus(t, requestLink(handler, admin, adminID), http.StatusConflict)
	requireStatus(t, requestLink(handler, admin, 9999), http.StatusNotFound)
	requireStatus(t, requestLink(handler, admin, "abc"), http.StatusNotFound)
	_, inactive := newEmployee(t, "inativa@empresa.example")
	exec(t, `UPDATE users SET is_active = false WHERE id = $1`, inactive)
	requireStatus(t, requestLink(handler, admin, inactive), http.StatusConflict)
	if n := count(t, `SELECT count(*) FROM password_links`); n != 0 {
		t.Fatalf("%d links criados, esperado nenhum", n)
	}
}

func TestListAccountsShowsAccess(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, admin := loggedInAdmin(t, handler)
	_, invited := newEmployee(t, "convidada@empresa.example")
	_, expired := newEmployee(t, "vencida@empresa.example")
	newLink(t, handler, admin, invited)
	newLink(t, handler, admin, expired)
	exec(t, `UPDATE password_links SET expires_at = now() - interval '1 hour' WHERE user_id = $1`, expired)

	res := call(handler, http.MethodGet, "/api/accounts", "10.0.0.1", admin, nil)
	requireStatus(t, res, http.StatusOK)
	var list []struct {
		Email                 string
		IsActive, HasPassword bool
		LinkExpiresAt         *time.Time
	}
	decode(t, res, &list)
	got := ""
	for _, a := range list {
		got += fmt.Sprintln(a.Email, a.IsActive, a.HasPassword, a.LinkExpiresAt != nil)
	}
	want := "admin@empresa.example true true false\n" +
		"convidada@empresa.example true false true\n" +
		"vencida@empresa.example true false false\n"
	if got != want {
		t.Fatalf("lista:\n%sesperado:\n%s", got, want)
	}
}
