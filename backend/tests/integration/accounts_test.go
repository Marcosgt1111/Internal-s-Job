package integration

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"internaljobsite/internal/accounts"
	"internaljobsite/internal/dashboard"
	"internaljobsite/internal/employees"
	"internaljobsite/internal/organization"
	"internaljobsite/internal/platform/httpapi"
	"internaljobsite/internal/promotions"
	"internaljobsite/internal/reviews"
)

const sessionCookie = "__Host-ijs_session"

// testPassword muda a cada execução: nenhuma senha fica escrita no repositório.
var testPassword = rand.Text()

func newAccounts(t *testing.T) (*accounts.Service, http.Handler) {
	t.Helper()
	service, err := accounts.NewService(pool)
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := accounts.NewHandler(service, logger, true, "https://rh.marking.test")
	people := employees.NewHandler(employees.NewService(pool, time.UTC), handler, logger)
	feedback := reviews.NewHandler(reviews.NewService(pool, time.UTC), handler, logger)
	panel := dashboard.NewHandler(dashboard.NewService(pool, time.UTC), handler, logger)
	structure := organization.NewHandler(organization.NewService(pool), handler, logger)
	careers := promotions.NewHandler(promotions.NewService(pool, time.UTC), handler, logger)
	return service, httpapi.NewHandler(pool, logger, handler, people, feedback, panel, structure, careers)
}

func setPassword(t *testing.T, userID int64) {
	t.Helper()
	hash, err := accounts.HashPassword(context.Background(), testPassword)
	if err != nil {
		t.Fatal(err)
	}
	exec(t, `UPDATE users SET password_hash = $2 WHERE id = $1`, userID, hash)
}

func exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func count(t *testing.T, sql string, args ...any) (n int) {
	t.Helper()
	if err := pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func call(handler http.Handler, method, path, ip string, cookie *http.Cookie, body any) *http.Response {
	var payload bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&payload).Encode(body)
	}
	req := httptest.NewRequest(method, path, &payload)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Real-IP", ip)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec.Result()
}

func login(handler http.Handler, email, password, ip string) *http.Response {
	return call(handler, http.MethodPost, "/api/auth/login", ip, nil,
		map[string]string{"email": email, "password": password})
}

func sessionStatus(handler http.Handler, cookie *http.Cookie) int {
	return call(handler, http.MethodGet, "/api/auth/session", "10.0.0.1", cookie, nil).StatusCode
}

func requireStatus(t *testing.T, res *http.Response, want int) {
	t.Helper()
	if res.StatusCode != want {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("status = %d, esperado %d: %s", res.StatusCode, want, body)
	}
}

func cookieOf(t *testing.T, res *http.Response) *http.Cookie {
	t.Helper()
	for _, cookie := range res.Cookies() {
		if cookie.Name == sessionCookie {
			return cookie
		}
	}
	t.Fatal("resposta sem o cookie de sessão")
	return nil
}

// loggedIn cria uma pessoa com senha e devolve a sessão dela.
func loggedIn(t *testing.T, handler http.Handler, email string) (employeeID, userID int64, cookie *http.Cookie) {
	t.Helper()
	employeeID, userID = newEmployee(t, email)
	setPassword(t, userID)
	res := login(handler, email, testPassword, "10.0.0.1")
	requireStatus(t, res, http.StatusOK)
	return employeeID, userID, cookieOf(t, res)
}

func TestLoginSessionAndLogout(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	employeeID, userID, _ := loggedIn(t, handler, "lider@empresa.example")
	exec(t, `WITH d AS (INSERT INTO departments (name) VALUES ('Eng') RETURNING id)
		INSERT INTO teams (department_id, name, leader_id) SELECT id, 'Plataforma', $1 FROM d`, employeeID)

	// O e-mail aceita maiúsculas e espaços em volta.
	res := login(handler, "  Lider@Empresa.example ", testPassword, "10.0.0.1")
	requireStatus(t, res, http.StatusOK)
	cookie := cookieOf(t, res)
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" ||
		cookie.Domain != "" || cookie.MaxAge != 8*60*60 {
		t.Fatalf("cookie sem as proteções esperadas: %+v", cookie)
	}

	res = call(handler, http.MethodGet, "/api/auth/session", "10.0.0.1", cookie, nil)
	requireStatus(t, res, http.StatusOK)
	var got map[string]any
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"name": "lider@empresa.example", "email": "lider@empresa.example", "role": "employee",
		"isLeader": true, "employeeId": float64(employeeID),
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("sessão = %v, esperado %v", got, want)
	}

	// Sair encerra a sessão no servidor: o cookie copiado não serve mais.
	requireStatus(t, call(handler, http.MethodPost, "/api/auth/logout", "10.0.0.1", cookie, nil), http.StatusNoContent)
	if status := sessionStatus(handler, cookie); status != http.StatusUnauthorized {
		t.Fatalf("sessão ainda vale depois de sair: %d", status)
	}
	if n := count(t, `SELECT count(*) FROM audit_log WHERE actor_user_id = $1 AND ip = '10.0.0.1'
		AND action IN ('login.succeeded', 'logout')`, userID); n != 3 {
		t.Fatalf("auditoria com %d registros, esperado 3", n)
	}
}

func TestLoginFailuresLookTheSame(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, active := newEmployee(t, "ativa@empresa.example")
	_, inactive := newEmployee(t, "inativa@empresa.example")
	newEmployee(t, "semsenha@empresa.example")
	setPassword(t, active)
	setPassword(t, inactive)
	exec(t, `UPDATE users SET is_active = false WHERE id = $1`, inactive)

	var first string
	for _, tc := range []struct{ email, password string }{
		{"ativa@empresa.example", "senha errada de teste"},
		{"ninguem@empresa.example", testPassword},
		{"inativa@empresa.example", testPassword},
		{"semsenha@empresa.example", testPassword},
		{"", ""},
		{"nulo\x00@empresa.example", testPassword},
	} {
		res := login(handler, tc.email, tc.password, "10.0.0.1")
		requireStatus(t, res, http.StatusUnauthorized)
		body, _ := io.ReadAll(res.Body)
		if first == "" {
			first = string(body)
		}
		if string(body) != first || len(res.Cookies()) != 0 {
			t.Fatalf("%q: resposta diferente: %s", tc.email, body)
		}
	}
}

func TestLoginIsRateLimited(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, user := newEmployee(t, "pessoa@empresa.example")
	setPassword(t, user)

	// Tentativas ao mesmo tempo também contam: só 5 chegam a conferir a senha.
	var wg sync.WaitGroup
	statuses := make(chan int, 20)
	for range 20 {
		wg.Go(func() {
			statuses <- login(handler, "pessoa@empresa.example", "senha errada de teste", "10.0.0.1").StatusCode
		})
	}
	wg.Wait()
	close(statuses)
	checked := 0
	for status := range statuses {
		if status == http.StatusUnauthorized {
			checked++
		} else if status != http.StatusTooManyRequests {
			t.Fatalf("status inesperado: %d", status)
		}
	}
	if checked > 5 {
		t.Fatalf("%d tentativas conferiram a senha, esperado no máximo 5", checked)
	}

	for range 5 - checked {
		login(handler, "pessoa@empresa.example", "senha errada de teste", "10.0.0.1")
	}
	res := login(handler, "pessoa@empresa.example", testPassword, "10.0.0.1")
	requireStatus(t, res, http.StatusTooManyRequests)
	if res.Header.Get("Retry-After") != "900" {
		t.Fatalf("Retry-After = %q", res.Header.Get("Retry-After"))
	}

	// De outro endereço, a própria pessoa ainda entra.
	requireStatus(t, login(handler, "pessoa@empresa.example", testPassword, "10.0.0.2"), http.StatusOK)

	// Passada a janela, o endereço bloqueado volta a funcionar.
	exec(t, `UPDATE login_attempts SET attempted_at = now() - interval '16 minutes'`)
	requireStatus(t, login(handler, "pessoa@empresa.example", testPassword, "10.0.0.1"), http.StatusOK)
}

func TestLoginLimitsAttacksSpreadOverAddressesAndAccounts(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	insert := `INSERT INTO login_attempts (account_hash, ip)
		SELECT sha256(convert_to(%s, 'UTF8')), %s::inet FROM generate_series(1, %d) n`

	exec(t, fmt.Sprintf(insert, `'alvo@empresa.example'`, `('10.1.0.' || n)`, 20))
	requireStatus(t, login(handler, "alvo@empresa.example", testPassword, "10.0.0.9"), http.StatusTooManyRequests)

	exec(t, fmt.Sprintf(insert, `'conta' || n`, `'10.2.0.1'`, 50))
	requireStatus(t, login(handler, "outra@empresa.example", testPassword, "10.2.0.1"), http.StatusTooManyRequests)
}

func TestSessionEnds(t *testing.T) {
	cases := map[string]string{
		"30 minutos sem uso": `UPDATE sessions SET last_seen_at = now() - interval '31 minutes'`,
		"8 horas no total":   `UPDATE sessions SET created_at = now() - interval '9 hours', expires_at = now() - interval '1 hour'`,
		"usuário desativado": `UPDATE users SET is_active = false`,
	}
	for name, sql := range cases {
		t.Run(name, func(t *testing.T) {
			reset(t)
			_, handler := newAccounts(t)
			_, _, cookie := loggedIn(t, handler, "pessoa@empresa.example")
			if status := sessionStatus(handler, cookie); status != http.StatusOK {
				t.Fatalf("sessão nova: %d", status)
			}
			exec(t, sql)
			if status := sessionStatus(handler, cookie); status != http.StatusUnauthorized {
				t.Fatalf("status = %d, esperado 401", status)
			}
		})
	}
}

func TestUsingTheSessionRenewsIdleTime(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, _, cookie := loggedIn(t, handler, "pessoa@empresa.example")
	exec(t, `UPDATE sessions SET last_seen_at = now() - interval '20 minutes'`)
	if status := sessionStatus(handler, cookie); status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if n := count(t, `SELECT count(*) FROM sessions WHERE last_seen_at > now() - interval '1 minute'`); n != 1 {
		t.Fatal("o uso não renovou a sessão")
	}
}

func TestNewLoginReplacesPreviousSession(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, _, old := loggedIn(t, handler, "pessoa@empresa.example")

	res := call(handler, http.MethodPost, "/api/auth/login", "10.0.0.1", old,
		map[string]string{"email": "pessoa@empresa.example", "password": testPassword})
	requireStatus(t, res, http.StatusOK)
	if sessionStatus(handler, old) != http.StatusUnauthorized || sessionStatus(handler, cookieOf(t, res)) != http.StatusOK {
		t.Fatal("só a sessão nova deveria valer")
	}
}

func TestSaveAdmin(t *testing.T) {
	reset(t)
	ctx := context.Background()
	service, handler := newAccounts(t)

	if err := service.SaveAdmin(ctx, "RH@empresa.example", "Pessoa do RH", testPassword, false); err != nil {
		t.Fatal(err)
	}
	res := login(handler, "rh@empresa.example", testPassword, "10.0.0.1")
	requireStatus(t, res, http.StatusOK)
	cookie := cookieOf(t, res)
	var got struct {
		Name, Role string
		EmployeeID *int64 `json:"employeeId"`
	}
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Name != "Pessoa do RH" || got.Role != "admin" || got.EmployeeID != nil {
		t.Fatalf("admin inesperado: %+v", got)
	}

	// Trocar uma senha existente exige pedir isso de forma explícita, e derruba as sessões.
	if err := service.SaveAdmin(ctx, "rh@empresa.example", "X", testPassword, false); !errors.Is(err, accounts.ErrAdminHasPassword) {
		t.Fatalf("erro = %v", err)
	}
	if err := service.SaveAdmin(ctx, "rh@empresa.example", "Pessoa do RH", rand.Text(), true); err != nil {
		t.Fatal(err)
	}
	if sessionStatus(handler, cookie) != http.StatusUnauthorized {
		t.Fatal("a troca de senha deveria encerrar as sessões")
	}
	requireStatus(t, login(handler, "rh@empresa.example", testPassword, "10.0.0.1"), http.StatusUnauthorized)
}
