package integration

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// dayAgo devolve a data de n dias atrás: a API usa o relógio real.
func dayAgo(n int) string {
	return time.Now().UTC().AddDate(0, 0, -n).Format(time.DateOnly)
}

func validReview() map[string]any {
	return map[string]any{
		"date": dayAgo(0), "score": 4, "deliveries": "Entrega secreta", "strengths": "", "improvements": "",
	}
}

func createReview(handler http.Handler, cookie *http.Cookie, employeeID any, body map[string]any) *http.Response {
	return call(handler, http.MethodPost, fmt.Sprintf("/api/employees/%v/reviews", employeeID), "10.0.0.1", cookie, body)
}

func updateReview(handler http.Handler, cookie *http.Cookie, id any, body map[string]any) *http.Response {
	return call(handler, http.MethodPut, fmt.Sprintf("/api/reviews/%v", id), "10.0.0.1", cookie, body)
}

func requireError(t *testing.T, res *http.Response, status int, code string) {
	t.Helper()
	if got := errorCode(t, res); res.StatusCode != status || got != code {
		t.Errorf("recebi %d %q, esperado %d %q", res.StatusCode, got, status, code)
	}
}

type savedReview struct {
	ID           int64
	NextFeedback struct{ DueDate, Status string }
}

func requireSaved(t *testing.T, res *http.Response, status int) (saved savedReview) {
	t.Helper()
	requireStatus(t, res, status)
	decode(t, res, &saved)
	return saved
}

// oldHire deixa a admissão longe das datas usadas nos testes.
func oldHire(t *testing.T) {
	t.Helper()
	exec(t, `UPDATE employees SET hire_date = '2020-01-10'`)
}

func TestWhoCanReviewWhom(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, admin := loggedInAdmin(t, handler)
	leaderID, _, leader := loggedIn(t, handler, "ana@empresa.example")
	memberID, _, member := loggedIn(t, handler, "bia@empresa.example")
	inactiveID, inactiveUser := newEmployee(t, "caio@empresa.example")
	otherID, _ := newEmployee(t, "davi@empresa.example")
	teamlessID, _ := newEmployee(t, "eva@empresa.example")
	oldHire(t)
	team := newTeam(t, "Plataforma", leaderID)
	for _, id := range []int64{leaderID, memberID, inactiveID} {
		joinTeam(t, id, team)
	}
	joinTeam(t, otherID, newTeam(t, "Dados", 0))
	exec(t, `UPDATE users SET is_active = false WHERE id = $1`, inactiveUser)

	// A lista e o perfil anunciam a mesma regra que o registro aplica.
	reviewable := func(cookie *http.Cookie) string {
		var list []struct {
			ID        int64
			Name      string
			CanReview bool
		}
		decode(t, call(handler, http.MethodGet, "/api/employees", "10.0.0.1", cookie, nil), &list)
		var names []string
		for _, person := range list {
			var profile struct {
				NewReviewWindow *struct{ MinDate, MaxDate string }
			}
			decode(t, getEmployee(handler, cookie, person.ID), &profile)
			if person.CanReview != (profile.NewReviewWindow != nil) {
				t.Errorf("%s: lista e perfil discordam", person.Name)
			}
			if person.CanReview {
				names = append(names, strings.TrimSuffix(person.Name, "@empresa.example"))
			}
		}
		return strings.Join(names, " ")
	}
	if got := reviewable(leader); got != "bia" {
		t.Errorf("o líder pode avaliar %q", got)
	}
	if got := reviewable(admin); got != "ana davi eva" {
		t.Errorf("o admin pode avaliar %q", got)
	}

	body := validReview()
	requireError(t, createReview(handler, nil, memberID, body), http.StatusUnauthorized, "no_session")
	requireError(t, createReview(handler, member, memberID, body), http.StatusForbidden, "forbidden")
	requireError(t, createReview(handler, leader, leaderID, body), http.StatusForbidden, "self_review")
	requireError(t, createReview(handler, admin, memberID, body), http.StatusForbidden, "has_leader")
	requireError(t, createReview(handler, admin, inactiveID, body), http.StatusConflict, "employee_inactive")
	for _, id := range []any{inactiveID, otherID, teamlessID, 9999, "abc"} {
		requireError(t, createReview(handler, leader, id, body), http.StatusNotFound, "employee_not_found")
	}
	if n := count(t, `SELECT count(*) FROM performance_reviews`); n != 0 {
		t.Fatalf("%d feedbacks gravados sem permissão", n)
	}

	requireSaved(t, createReview(handler, leader, memberID, body), http.StatusCreated)
	for _, id := range []int64{leaderID, otherID, teamlessID} {
		requireSaved(t, createReview(handler, admin, id, body), http.StatusCreated)
	}
	if got := reviewable(admin) + reviewable(leader); got != "" {
		t.Errorf("já avaliados hoje ainda aparecem: %q", got)
	}
}

func TestCreateReview(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	adminID, admin := loggedInAdmin(t, handler)
	id, _ := newEmployee(t, "ana@empresa.example")
	oldHire(t)
	if err := insertReview(id, adminID, dayAgo(60), 5); err != nil {
		t.Fatal(err)
	}
	body := validReview()

	long := strings.Repeat("ã", 4001)
	for _, tt := range []struct {
		field, code string
		value       any
	}{
		{"date", "invalid_date", ""},
		{"date", "invalid_date", "31/12/2026"},
		{"date", "invalid_date", dayAgo(-1)},
		{"date", "invalid_date", dayAgo(61)},
		{"date", "date_taken", dayAgo(60)},
		{"score", "invalid_score", 0},
		{"score", "invalid_score", 6},
		{"score", "invalid_json", 4.5},
		{"deliveries", "invalid_deliveries", " \n "},
		{"deliveries", "invalid_deliveries", long},
		{"strengths", "invalid_strengths", long},
		{"improvements", "invalid_improvements", long},
		{"reviewerUserId", "invalid_json", 1},
	} {
		if got := errorCode(t, createReview(handler, admin, id, with(body, tt.field, tt.value))); got != tt.code {
			t.Errorf("%s: código %q, esperado %q", tt.field, got, tt.code)
		}
	}
	if n := count(t, `SELECT count(*) FROM performance_reviews`); n != 1 {
		t.Fatal("feedback inválido gravado")
	}

	// O maior texto aceito cabe no limite do corpo, mesmo com caracteres de 4 bytes.
	largest := strings.Repeat("🚀", 4000)
	full := with(with(with(body, "deliveries", largest), "strengths", largest), "improvements", largest)
	saved := requireSaved(t, createReview(handler, admin, id, full), http.StatusCreated)
	if saved.NextFeedback.Status != "ok" || saved.NextFeedback.DueDate <= dayAgo(-150) {
		t.Errorf("próximo feedback: %+v", saved.NextFeedback)
	}
	if n := count(t, `SELECT count(*) FROM performance_reviews WHERE id = $1 AND employee_id = $2
		AND reviewer_user_id = $3 AND score = 4 AND char_length(strengths) = 4000`, saved.ID, id, adminID); n != 1 {
		t.Fatal("feedback diferente do enviado")
	}

	// Perfil e lista já refletem a nota e o prazo novos.
	var profile struct {
		NextFeedback struct{ DueDate string }
		Reviews      []struct{ Score int }
	}
	decode(t, getEmployee(handler, admin, id), &profile)
	var list []struct {
		AverageScore float64
		NextFeedback struct{ DueDate string }
	}
	decode(t, call(handler, http.MethodGet, "/api/employees", "10.0.0.1", admin, nil), &list)
	if profile.NextFeedback.DueDate != saved.NextFeedback.DueDate || profile.Reviews[0].Score != 4 ||
		list[0].NextFeedback.DueDate != saved.NextFeedback.DueDate || list[0].AverageScore != 4.5 {
		t.Errorf("perfil %+v e lista %+v desatualizados", profile, list)
	}

	if n := count(t, `SELECT count(*) FROM audit_log WHERE action = 'review.created' AND entity = 'review'
		AND entity_id = $1 AND actor_user_id = $2 AND ip = '10.0.0.1'
		AND details = jsonb_build_object('employeeId', $3::bigint)`, saved.ID, adminID, id); n != 1 {
		t.Fatal("registro sem a auditoria esperada")
	}
}

func TestDatesStartAtHire(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, admin := loggedInAdmin(t, handler)
	id, _ := newEmployee(t, "ana@empresa.example")
	exec(t, `UPDATE employees SET hire_date = $2::text::date WHERE id = $1`, id, dayAgo(10))
	requireError(t, createReview(handler, admin, id, with(validReview(), "date", dayAgo(11))),
		http.StatusUnprocessableEntity, "invalid_date")
	requireSaved(t, createReview(handler, admin, id, with(validReview(), "date", dayAgo(10))), http.StatusCreated)

	future, _ := newEmployee(t, "bia@empresa.example")
	exec(t, `UPDATE employees SET hire_date = $2::text::date WHERE id = $1`, future, dayAgo(-10))
	requireError(t, createReview(handler, admin, future, validReview()), http.StatusConflict, "no_date_left")
}

func TestSimultaneousReviewsSaveOnlyOne(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, admin := loggedInAdmin(t, handler)
	id, _ := newEmployee(t, "ana@empresa.example")
	oldHire(t)

	codes := make([]int, 5)
	var wg sync.WaitGroup
	for i := range codes {
		wg.Go(func() { codes[i] = createReview(handler, admin, id, validReview()).StatusCode })
	}
	wg.Wait()
	created := 0
	for _, code := range codes {
		switch code {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
		default:
			t.Errorf("resposta inesperada: %d", code)
		}
	}
	if created != 1 || count(t, `SELECT count(*) FROM audit_log WHERE action = 'review.created'`) != 1 {
		t.Errorf("%d registros aceitos", created)
	}
}

// A pessoa muda de time ou é desativada enquanto o formulário está aberto.
func TestReachIsCheckedWhenSaving(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	leaderID, _, leader := loggedIn(t, handler, "ana@empresa.example")
	movedID, _ := newEmployee(t, "bia@empresa.example")
	inactiveID, inactiveUser := newEmployee(t, "caio@empresa.example")
	oldHire(t)
	team := newTeam(t, "Plataforma", leaderID)
	joinTeam(t, movedID, team)
	joinTeam(t, inactiveID, team)
	saved := requireSaved(t, createReview(handler, leader, movedID, with(validReview(), "date", dayAgo(3))), http.StatusCreated)

	joinTeam(t, movedID, newTeam(t, "Dados", 0))
	exec(t, `UPDATE users SET is_active = false WHERE id = $1`, inactiveUser)
	requireError(t, createReview(handler, leader, movedID, validReview()), http.StatusNotFound, "employee_not_found")
	requireError(t, createReview(handler, leader, inactiveID, validReview()), http.StatusNotFound, "employee_not_found")
	requireError(t, updateReview(handler, leader, saved.ID, validReview()), http.StatusNotFound, "employee_not_found")

	// Quem deixa de liderar perde a tela inteira.
	exec(t, `UPDATE teams SET leader_id = NULL`)
	requireError(t, createReview(handler, leader, movedID, validReview()), http.StatusForbidden, "forbidden")
	if n := count(t, `SELECT count(*) FROM performance_reviews`); n != 1 {
		t.Fatal("feedback gravado fora do alcance")
	}
}

func TestUpdateReview(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, admin := loggedInAdmin(t, handler)
	id, _ := newEmployee(t, "ana@empresa.example")
	oldHire(t)
	first := requireSaved(t, createReview(handler, admin, id, with(validReview(), "date", dayAgo(40))), http.StatusCreated)
	last := requireSaved(t, createReview(handler, admin, id, validReview()), http.StatusCreated)
	otherAdmin := newAdmin(t, "outro@empresa.example")
	setPassword(t, otherAdmin)
	other := cookieOf(t, login(handler, "outro@empresa.example", testPassword, "10.0.0.2"))

	editable := func(cookie *http.Cookie) string {
		var profile struct {
			Reviews []struct {
				ID         int64
				EditWindow *struct{ MinDate, MaxDate string }
			}
		}
		decode(t, getEmployee(handler, cookie, id), &profile)
		var ids []string
		for _, r := range profile.Reviews {
			if r.EditWindow != nil {
				ids = append(ids, fmt.Sprint(r.ID, r.EditWindow.MinDate, r.EditWindow.MaxDate))
			}
		}
		return strings.Join(ids, " ")
	}
	if got, want := editable(admin), fmt.Sprint(last.ID, dayAgo(39), dayAgo(0)); got != want {
		t.Errorf("correção oferecida: %q, esperado %q", got, want)
	}
	if got := editable(other); got != "" {
		t.Errorf("correção oferecida a quem não registrou: %q", got)
	}

	body := with(with(validReview(), "date", dayAgo(5)), "score", 2)
	requireError(t, updateReview(handler, admin, first.ID, body), http.StatusConflict, "review_locked")
	requireError(t, updateReview(handler, other, last.ID, body), http.StatusConflict, "review_locked")
	requireError(t, updateReview(handler, admin, 9999, body), http.StatusNotFound, "employee_not_found")
	requireError(t, updateReview(handler, admin, last.ID, with(body, "date", dayAgo(40))),
		http.StatusUnprocessableEntity, "invalid_date")

	requireSaved(t, updateReview(handler, admin, last.ID, body), http.StatusOK)
	requireSaved(t, updateReview(handler, admin, last.ID, body), http.StatusOK) // nada mudou: não audita
	if n := count(t, `SELECT count(*) FROM performance_reviews WHERE id = $1 AND score = 2
		AND review_date = $2::text::date`, last.ID, dayAgo(5)); n != 1 {
		t.Fatal("correção não gravada")
	}
	if n := count(t, `SELECT count(*) FROM audit_log WHERE action = 'review.updated' AND entity_id = $1
		AND details = jsonb_build_object('employeeId', $2::bigint, 'fields', '["date", "score"]'::jsonb)`,
		last.ID, id); n != 1 {
		t.Fatal("correção sem a auditoria esperada")
	}

	exec(t, `UPDATE performance_reviews SET created_at = now() - interval '24 hours 1 minute'`)
	if got := editable(admin); got != "" {
		t.Errorf("correção oferecida fora do prazo: %q", got)
	}
	requireError(t, updateReview(handler, admin, last.ID, validReview()), http.StatusConflict, "review_locked")
	res := call(handler, http.MethodDelete, fmt.Sprintf("/api/reviews/%d", last.ID), "10.0.0.1", admin, nil)
	requireStatus(t, res, http.StatusMethodNotAllowed)

	// Nenhum texto do feedback chega à auditoria.
	rows, err := pool.Query(context.Background(), `SELECT details::text FROM audit_log`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var details string
		if err := rows.Scan(&details); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(details, "secreta") {
			t.Errorf("texto na auditoria: %s", details)
		}
	}
}
