package integration

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func getMe(handler http.Handler, cookie *http.Cookie) *http.Response {
	return call(handler, http.MethodGet, "/api/me", "10.0.0.1", cookie, nil)
}

func readBody(t *testing.T, res *http.Response) string {
	t.Helper()
	requireStatus(t, res, http.StatusOK)
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

type mySpace struct {
	Name            string
	Leader          *string
	BaseSalaryCents int64
	NextFeedback    struct{ DueDate, Status string }
	Reviews         []struct {
		Date, Reviewer, Deliveries string
		Score                      int
	}
	PendingReviews []struct {
		Date        string
		VisibleFrom time.Time
	}
	Career []struct{ Title, Level, Justification string }
}

func TestMeComesFromTheSession(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, admin := loggedInAdmin(t, handler)
	leaderID, _, leader := loggedIn(t, handler, "ana@empresa.example")
	memberID, _, member := loggedIn(t, handler, "bia@empresa.example")
	team := newTeam(t, "Plataforma", leaderID)
	joinTeam(t, leaderID, team)
	joinTeam(t, memberID, team)
	exec(t, `UPDATE positions SET base_salary_cents = 7654321`)
	promote(t, memberID, newPosition(t, "Suporte", "junior"), int64(count(t, `SELECT id FROM positions WHERE title = 'Dev'`)), dayAgo(5))

	requireError(t, getMe(handler, nil), http.StatusUnauthorized, "no_session")
	requireError(t, getMe(handler, admin), http.StatusNotFound, "no_employee_record")

	var got mySpace
	decode(t, getMe(handler, member), &got)
	if got.Name != "bia@empresa.example" || got.BaseSalaryCents != 7654321 || got.Leader == nil ||
		*got.Leader != "ana@empresa.example" {
		t.Errorf("meu espaço: %+v", got)
	}
	if len(got.Career) != 2 || got.Career[1].Title != "Suporte" || got.Career[0].Justification != "" {
		t.Errorf("trajetória: %+v", got.Career)
	}
	// Um id no endereço é ignorado.
	res := call(handler, http.MethodGet, fmt.Sprintf("/api/me?id=%d", leaderID), "10.0.0.1", member, nil)
	if body := readBody(t, res); !strings.Contains(body, "bia@") {
		t.Errorf("respondeu outra pessoa: %s", body)
	}

	// Quem lidera o próprio time conversa com a administração.
	got = mySpace{}
	decode(t, getMe(handler, leader), &got)
	if got.Name != "ana@empresa.example" || got.Leader != nil {
		t.Errorf("meu espaço do líder: %+v", got)
	}
	// O salário do time continua fora do Painel.
	if body := readBody(t, call(handler, http.MethodGet, "/api/dashboard", "10.0.0.1", leader, nil)); strings.Contains(body, "7654321") || strings.Contains(strings.ToLower(body), "salary") {
		t.Errorf("o painel expõe o salário: %s", body)
	}
}

// A justificativa da promoção é da gestão: some também no próprio perfil, que líderes e
// administradores conseguem abrir.
func TestOwnProfileHidesJustification(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, admin := loggedInAdmin(t, handler)
	id, userID, cookie := loggedIn(t, handler, "ana@empresa.example")
	joinTeam(t, id, newTeam(t, "Plataforma", id))
	promote(t, id, newPosition(t, "Suporte", "junior"), int64(count(t, `SELECT id FROM positions WHERE title = 'Dev'`)), dayAgo(5))

	if body := readBody(t, getEmployee(handler, cookie, id)); strings.Contains(body, "justification") {
		t.Errorf("o líder recebe o campo da própria justificativa: %s", body)
	}
	if body := readBody(t, getMe(handler, cookie)); strings.Contains(body, "justification") {
		t.Errorf("Meu espaço envia o campo da justificativa: %s", body)
	}
	if body := readBody(t, getEmployee(handler, admin, id)); !strings.Contains(body, "Justificativa interna") {
		t.Error("a administração deixou de ver a justificativa")
	}
	exec(t, `UPDATE users SET role = 'admin' WHERE id = $1`, userID)
	if body := readBody(t, getEmployee(handler, cookie, id)); strings.Contains(body, "justification") {
		t.Errorf("o admin vê a própria justificativa: %s", body)
	}
}

func TestOwnReviewAppearsAfterTheEditPeriod(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, admin := loggedInAdmin(t, handler)
	id, _, cookie := loggedIn(t, handler, "ana@empresa.example")
	joinTeam(t, id, newTeam(t, "Plataforma", id)) // lidera: também abre o próprio perfil e a lista
	oldHire(t)
	saved := requireSaved(t, createReview(handler, admin, id, validReview()), http.StatusCreated)

	profile := fmt.Sprintf("/api/employees/%d", id)
	for _, path := range []string{"/api/me", profile} {
		body := readBody(t, call(handler, http.MethodGet, path, "10.0.0.1", cookie, nil))
		if strings.Contains(body, "secreta") || strings.Contains(body, `"score"`) {
			t.Errorf("%s adianta o feedback: %s", path, body)
		}
	}
	average := func() *float64 {
		var list []struct{ AverageScore *float64 }
		decode(t, call(handler, http.MethodGet, "/api/employees", "10.0.0.1", cookie, nil), &list)
		return list[0].AverageScore
	}
	if got := average(); got != nil {
		t.Errorf("a lista adianta a nota: %v", *got)
	}

	var got mySpace
	decode(t, getMe(handler, cookie), &got)
	if len(got.Reviews) != 0 || len(got.PendingReviews) != 1 || got.PendingReviews[0].Date != dayAgo(0) {
		t.Fatalf("antes do prazo: %+v", got)
	}
	if wait := time.Until(got.PendingReviews[0].VisibleFrom); wait < 23*time.Hour || wait > 24*time.Hour {
		t.Errorf("liberado em %v", wait)
	}
	if got.NextFeedback.DueDate != saved.NextFeedback.DueDate {
		t.Errorf("prazo %s, esperado %s", got.NextFeedback.DueDate, saved.NextFeedback.DueDate)
	}
	// A administração continua vendo na hora.
	if body := readBody(t, getEmployee(handler, admin, id)); !strings.Contains(body, "secreta") {
		t.Error("o admin deixou de ver o feedback")
	}

	exec(t, `UPDATE performance_reviews SET created_at = now() - interval '24 hours 1 minute'`)
	got = mySpace{}
	decode(t, getMe(handler, cookie), &got)
	if len(got.PendingReviews) != 0 || len(got.Reviews) != 1 || got.Reviews[0].Score != 4 ||
		got.Reviews[0].Deliveries != "Entrega secreta" || got.Reviews[0].Reviewer != "Administração" {
		t.Errorf("depois do prazo: %+v", got)
	}
	if got := average(); got == nil || *got != 4 {
		t.Errorf("média depois do prazo: %v", got)
	}
}
