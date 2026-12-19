package integration

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

type panel struct {
	Totals                struct{ Overdue, DueSoon, OK, Active int }
	Departments, TeamsLed int
	Levels                map[string]int
	Upcoming              []struct {
		Name, Leader string
		CanReview    bool
	}
	Ready []struct {
		Name, Level, NextLevel string
		AverageScore           float64
	}
}

func getPanel(t *testing.T, handler http.Handler, cookie *http.Cookie) (p panel) {
	t.Helper()
	res := call(handler, http.MethodGet, "/api/dashboard", "10.0.0.1", cookie, nil)
	requireStatus(t, res, http.StatusOK)
	decode(t, res, &p)
	return p
}

// upcomingOf resume a lista: nome, líder e "*" em quem pode ser avaliado por quem consulta.
func upcomingOf(p panel) string {
	var items []string
	for _, person := range p.Upcoming {
		item := strings.TrimSuffix(person.Name, "@empresa.example")
		if person.Leader != "" {
			item += "<" + strings.TrimSuffix(person.Leader, "@empresa.example")
		}
		if person.CanReview {
			item += "*"
		}
		items = append(items, item)
	}
	return strings.Join(items, " ")
}

func hiredDaysAgo(t *testing.T, employeeID int64, days int) {
	t.Helper()
	exec(t, `UPDATE employees SET hire_date = $2::text::date WHERE id = $1`, employeeID, dayAgo(days))
}

func TestPanelFollowsReach(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, admin := loggedInAdmin(t, handler)
	leaderID, _, leader := loggedIn(t, handler, "ana@empresa.example")
	memberID, _, member := loggedIn(t, handler, "bia@empresa.example")
	inactiveID, inactiveUser := newEmployee(t, "caio@empresa.example")
	otherID, _ := newEmployee(t, "davi@empresa.example")
	teamlessID, _ := newEmployee(t, "eva@empresa.example")
	hiredDaysAgo(t, leaderID, 400)
	hiredDaysAgo(t, memberID, 300)
	hiredDaysAgo(t, inactiveID, 500)
	hiredDaysAgo(t, otherID, 170)
	hiredDaysAgo(t, teamlessID, 10)
	team := newTeam(t, "Plataforma", leaderID)
	for _, id := range []int64{leaderID, memberID, inactiveID} {
		joinTeam(t, id, team)
	}
	joinTeam(t, otherID, newTeam(t, "Dados", 0))
	exec(t, `UPDATE users SET is_active = false WHERE id = $1`, inactiveUser)

	got := getPanel(t, handler, admin)
	if fmt.Sprint(got.Totals) != "{2 1 1 4}" || got.Departments != 1 || got.Levels["pleno"] != 4 {
		t.Errorf("painel do admin: %+v", got)
	}
	// O admin vê quem tem líder, mas só registra quem não tem.
	if list := upcomingOf(got); list != "ana* bia<ana davi*" {
		t.Errorf("próximos do admin: %q", list)
	}

	// O líder não aparece no próprio Painel, nem quem é de outro time.
	got = getPanel(t, handler, leader)
	if fmt.Sprint(got.Totals) != "{1 0 0 1}" || got.TeamsLed != 1 || upcomingOf(got) != "bia<ana*" {
		t.Errorf("painel do líder: %+v", got)
	}

	// Líder com o time vazio recebe listas vazias, e não null.
	exec(t, `UPDATE employees SET team_id = NULL`)
	body, err := io.ReadAll(call(handler, http.MethodGet, "/api/dashboard", "10.0.0.1", leader, nil).Body)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"active":0`, `"levels":{}`, `"upcoming":[]`, `"ready":[]`} {
		if !strings.Contains(string(body), want) {
			t.Errorf("falta %s em %s", want, body)
		}
	}

	requireStatus(t, call(handler, http.MethodGet, "/api/dashboard", "10.0.0.1", member, nil), http.StatusForbidden)
	requireStatus(t, call(handler, http.MethodGet, "/api/dashboard", "10.0.0.1", nil, nil), http.StatusUnauthorized)
}

func TestUpcomingShowsFiveMostUrgent(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, admin := loggedInAdmin(t, handler)
	for i := range 7 {
		id, _ := newEmployee(t, fmt.Sprintf("p%d@empresa.example", i))
		hiredDaysAgo(t, id, 200+10*i) // espaçadas: o fim do mês criaria empates
	}
	got := getPanel(t, handler, admin)
	if got.Totals.Overdue != 7 || upcomingOf(got) != "p6* p5* p4* p3* p2*" {
		t.Errorf("%d atrasados, lista %q", got.Totals.Overdue, upcomingOf(got))
	}
}

func newPosition(t *testing.T, title, level string) (id int64) {
	t.Helper()
	err := pool.QueryRow(context.Background(), `INSERT INTO positions (title, level, base_salary_cents)
		VALUES ($1, $2::text::position_level, 1) RETURNING id`, title, level).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func promote(t *testing.T, employeeID, from, to int64, date string) {
	t.Helper()
	exec(t, `INSERT INTO promotions (employee_id, old_position_id, new_position_id, effective_date, justification)
		VALUES ($1, $2, $3, $4::text::date, 'Justificativa interna')`, employeeID, from, to, date)
	exec(t, `UPDATE employees SET position_id = $2 WHERE id = $1`, employeeID, to)
}

func TestReadyCountsOnlyTheCurrentLevel(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	adminID, admin := loggedInAdmin(t, handler)
	junior, pleno := newPosition(t, "Suporte", "junior"), newPosition(t, "Suporte", "pleno")
	data, specialist := newPosition(t, "Dados", "pleno"), newPosition(t, "Dados", "specialist")

	person := func(name string, position int64, scores ...int) int64 {
		id, _ := newEmployee(t, name+"@empresa.example")
		hiredDaysAgo(t, id, 2500)
		exec(t, `UPDATE employees SET position_id = $2 WHERE id = $1`, id, position)
		for i, score := range scores { // do mais recente ao mais antigo, um a cada 180 dias
			if err := insertReview(id, adminID, dayAgo(10+180*i), score); err != nil {
				t.Fatal(err)
			}
		}
		return id
	}
	person("pronta", junior, 5, 4)
	person("media-baixa", junior, 5, 4, 4)
	person("um-feedback", junior, 5)
	// 4,46 aparece como 4,5, mas não basta.
	person("quase", pleno, 5, 5, 5, 5, 5, 5, 4, 4, 4, 4, 4, 4, 4)
	person("especialista", specialist, 5, 5)
	// As notas baixas de antes da promoção não contam.
	promote(t, person("subiu", junior, 5, 5, 5, 1, 1), junior, pleno, dayAgo(500))
	promote(t, person("subiu-ha-pouco", junior, 5, 5), junior, pleno, dayAgo(300))
	// Trocar de cargo no mesmo nível não recomeça a contagem.
	promote(t, person("trocou-de-cargo", pleno, 5, 5), pleno, data, dayAgo(100))

	got := getPanel(t, handler, admin)
	var names []string
	for _, r := range got.Ready {
		names = append(names, strings.TrimSuffix(r.Name, "@empresa.example"))
	}
	if !slices.Equal(names, []string{"subiu", "trocou-de-cargo", "pronta"}) {
		t.Fatalf("prontos: %v", names)
	}
	if r := got.Ready[2]; r.AverageScore != 4.5 || r.Level != "junior" || r.NextLevel != "pleno" {
		t.Errorf("pronta: %+v", r)
	}
}
