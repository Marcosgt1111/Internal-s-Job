package integration

import (
	"context"
	"fmt"
	"io"
	"maps"
	"net/http"
	"strings"
	"testing"
	"time"
)

// newTeam cria um time, com ou sem líder (zero).
func newTeam(t *testing.T, name string, leaderID int64) (teamID int64) {
	t.Helper()
	err := pool.QueryRow(context.Background(), `WITH d AS (
			INSERT INTO departments (name) VALUES ('Engenharia')
			ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name RETURNING id
		)
		INSERT INTO teams (department_id, name, leader_id) SELECT id, $1, NULLIF($2::bigint, 0) FROM d
		RETURNING id`, name, leaderID).Scan(&teamID)
	if err != nil {
		t.Fatal(err)
	}
	return teamID
}

func joinTeam(t *testing.T, employeeID, teamID int64) {
	t.Helper()
	exec(t, `UPDATE employees SET team_id = $2 WHERE id = $1`, employeeID, teamID)
}

func getEmployee(handler http.Handler, cookie *http.Cookie, id any) *http.Response {
	return call(handler, http.MethodGet, fmt.Sprintf("/api/employees/%v", id), "10.0.0.1", cookie, nil)
}

func listNames(t *testing.T, handler http.Handler, cookie *http.Cookie) string {
	t.Helper()
	res := call(handler, http.MethodGet, "/api/employees", "10.0.0.1", cookie, nil)
	requireStatus(t, res, http.StatusOK)
	var list []struct{ Name string }
	decode(t, res, &list)
	names := make([]string, len(list))
	for i, person := range list {
		names[i] = strings.TrimSuffix(person.Name, "@empresa.example")
	}
	return strings.Join(names, " ")
}

func TestLeaderSeesOnlyTheirTeam(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, admin := loggedInAdmin(t, handler)
	leaderID, _, leader := loggedIn(t, handler, "ana@empresa.example")
	memberID, _, member := loggedIn(t, handler, "bia@empresa.example")
	inactiveID, inactiveUser := newEmployee(t, "caio@empresa.example")
	otherID, _ := newEmployee(t, "davi@empresa.example")
	teamlessID, _ := newEmployee(t, "eva@empresa.example")
	team := newTeam(t, "Plataforma", leaderID)
	other := newTeam(t, "Dados", 0)
	for _, id := range []int64{leaderID, memberID, inactiveID} {
		joinTeam(t, id, team)
	}
	joinTeam(t, otherID, other)
	exec(t, `UPDATE users SET is_active = false WHERE id = $1`, inactiveUser)

	if got := listNames(t, handler, leader); got != "ana bia" {
		t.Errorf("lista do líder: %q", got)
	}
	if got := listNames(t, handler, admin); got != "ana bia caio davi eva" {
		t.Errorf("lista do admin: %q", got)
	}
	requireStatus(t, getEmployee(handler, leader, memberID), http.StatusOK)
	// Fora do alcance responde igual a quem não existe.
	for _, id := range []any{inactiveID, otherID, teamlessID, 9999, "abc"} {
		requireStatus(t, getEmployee(handler, leader, id), http.StatusNotFound)
	}
	requireStatus(t, getEmployee(handler, admin, inactiveID), http.StatusOK)

	// Quem não lidera não usa estas telas, nem para ver a si mesmo.
	for _, path := range []string{"", fmt.Sprintf("/%d", memberID)} {
		requireStatus(t, call(handler, http.MethodGet, "/api/employees"+path, "10.0.0.1", member, nil), http.StatusForbidden)
		requireStatus(t, call(handler, http.MethodGet, "/api/employees"+path, "10.0.0.1", nil, nil), http.StatusUnauthorized)
	}

	// Ao mudar de time, a pessoa sai do alcance do líder.
	joinTeam(t, memberID, other)
	requireStatus(t, getEmployee(handler, leader, memberID), http.StatusNotFound)
}

func TestNamesFollowPortugueseOrder(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, admin := loggedInAdmin(t, handler)
	for _, name := range []string{"Zeca", "Íris", "bruno", "Ivo"} {
		id, _ := newEmployee(t, strings.ToLower(name)+"@empresa.example")
		exec(t, `UPDATE employees SET full_name = $2 WHERE id = $1`, id, name)
	}
	if got := listNames(t, handler, admin); got != "bruno Íris Ivo Zeca" {
		t.Errorf("ordem: %q", got)
	}
}

func TestSalaryIsOnlyForAdmins(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, admin := loggedInAdmin(t, handler)
	leaderID, _, leader := loggedIn(t, handler, "ana@empresa.example")
	joinTeam(t, leaderID, newTeam(t, "Plataforma", leaderID))
	exec(t, `UPDATE positions SET base_salary_cents = 7654321`)

	read := func(cookie *http.Cookie, path string) string {
		res := call(handler, http.MethodGet, "/api/employees"+path, "10.0.0.1", cookie, nil)
		requireStatus(t, res, http.StatusOK)
		body, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	profile := fmt.Sprintf("/%d", leaderID)
	if body := read(admin, profile); !strings.Contains(body, `"baseSalaryCents":7654321`) {
		t.Errorf("admin sem salário: %s", body)
	}
	for name, body := range map[string]string{
		"lista do líder":     read(leader, ""),
		"perfil do líder":    read(leader, profile),
		"lista do admin":     read(admin, ""),
		"opções de cadastro": read(admin, "/options"),
	} {
		if strings.Contains(body, "7654321") || strings.Contains(strings.ToLower(body), "salary") {
			t.Errorf("%s expõe o salário: %s", name, body)
		}
	}
	if body := read(leader, profile); strings.Contains(body, `"admin"`) || strings.Contains(body, `"email"`) {
		t.Errorf("o líder recebeu dados da conta: %s", body)
	}
}

func TestProfileShowsFeedbackAndCareer(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	adminID, admin := loggedInAdmin(t, handler)
	id, _ := newEmployee(t, "ana@empresa.example")
	var position int64
	if err := pool.QueryRow(context.Background(), `INSERT INTO positions (title, level, base_salary_cents)
		VALUES ('Dev', 'junior', 1) RETURNING id`).Scan(&position); err != nil {
		t.Fatal(err)
	}
	exec(t, `INSERT INTO promotions (employee_id, old_position_id, new_position_id, effective_date, justification)
		SELECT id, $2, position_id, '2026-03-01', 'Autonomia' FROM employees WHERE id = $1`, id, position)
	for date, score := range map[string]int{"2026-02-10": 4, "2026-08-10": 5, "2026-05-10": 4} {
		if err := insertReview(id, adminID, date, score); err != nil {
			t.Fatal(err)
		}
	}

	var got struct {
		NextFeedback struct{ DueDate string }
		Reviews      []struct {
			Date, Reviewer string
			Score          int
		}
		Career []struct {
			Level, Since, Justification string
			Until                       *string
		}
		Admin struct{ CanChangePosition bool }
	}
	res := getEmployee(handler, admin, id)
	requireStatus(t, res, http.StatusOK)
	decode(t, res, &got)
	if got.NextFeedback.DueDate != "2027-02-10" || got.Admin.CanChangePosition {
		t.Errorf("perfil inesperado: %+v", got)
	}
	// O admin de teste não tem nome: o e-mail dele não pode aparecer no lugar.
	if fmt.Sprint(got.Reviews) != "[{2026-08-10 Administração 5} {2026-05-10 Administração 4} {2026-02-10 Administração 4}]" {
		t.Errorf("feedbacks: %v", got.Reviews)
	}
	if len(got.Career) != 2 || got.Career[0].Until != nil || got.Career[0].Level != "pleno" ||
		got.Career[0].Justification != "Autonomia" || got.Career[1].Level != "junior" ||
		got.Career[1].Since != "2026-01-10" || *got.Career[1].Until != "2026-02-28" {
		t.Errorf("trajetória: %+v", got.Career)
	}

	var list []struct{ AverageScore float64 }
	decode(t, call(handler, http.MethodGet, "/api/employees", "10.0.0.1", admin, nil), &list)
	if len(list) != 1 || list[0].AverageScore != 4.3 {
		t.Errorf("média: %+v", list)
	}
}

func validEmployee(t *testing.T) map[string]any {
	t.Helper()
	newEmployee(t, "modelo@empresa.example") // cria também o cargo
	return map[string]any{
		"name": " Íris Conceição ", "email": " Iris@Empresa.example ", "hireDate": "2026-02-02",
		"teamId": nil, "positionId": count(t, `SELECT id FROM positions`), "studyArea": "Física", "specialization": "",
	}
}

func with(base map[string]any, key string, value any) map[string]any {
	changed := maps.Clone(base)
	changed[key] = value
	return changed
}

func errorCode(t *testing.T, res *http.Response) string {
	t.Helper()
	var body struct{ Error struct{ Code string } }
	decode(t, res, &body)
	return body.Error.Code
}

func TestCreateEmployee(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, admin := loggedInAdmin(t, handler)
	body := validEmployee(t)
	create := func(cookie *http.Cookie, body map[string]any) *http.Response {
		return call(handler, http.MethodPost, "/api/employees", "10.0.0.1", cookie, body)
	}

	for want, invalid := range map[string]map[string]any{
		"invalid_name":           with(body, "name", "  "),
		"invalid_email":          with(body, "email", "Iris <iris@empresa.example>"),
		"invalid_hire_date":      with(body, "hireDate", time.Now().AddDate(2, 0, 0).Format(time.DateOnly)),
		"invalid_study_area":     with(body, "studyArea", "nulo\x00"),
		"invalid_specialization": with(body, "specialization", strings.Repeat("a", 121)),
		"unknown_option":         with(body, "teamId", 9999),
		"email_taken":            with(body, "email", "MODELO@empresa.example"),
		"invalid_json":           with(body, "role", "admin"), // o papel não é aceito
	} {
		if got := errorCode(t, create(admin, invalid)); got != want {
			t.Errorf("código %q, esperado %q", got, want)
		}
	}
	if n := count(t, `SELECT count(*) FROM users WHERE role = 'employee'`); n != 1 {
		t.Fatalf("cadastro recusado deixou conta para trás: %d", n)
	}

	res := create(admin, body)
	requireStatus(t, res, http.StatusCreated)
	var created struct{ ID int64 }
	decode(t, res, &created)
	if n := count(t, `SELECT count(*) FROM employees e JOIN users u ON u.id = e.user_id
		WHERE e.id = $1 AND e.full_name = 'Íris Conceição' AND u.email = 'iris@empresa.example'
		AND u.role = 'employee' AND u.password_hash IS NULL AND u.is_active`, created.ID); n != 1 {
		t.Fatal("cadastro diferente do enviado")
	}
	if n := count(t, `SELECT count(*) FROM audit_log WHERE action = 'employee.created'
		AND entity = 'employee' AND entity_id = $1 AND details = '{}'`, created.ID); n != 1 {
		t.Fatal("cadastro sem auditoria")
	}
}

func TestUpdateEmployee(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	adminID, admin := loggedInAdmin(t, handler)
	body := validEmployee(t)
	id, _, leader := loggedIn(t, handler, "ana@empresa.example")
	team := newTeam(t, "Plataforma", id)
	joinTeam(t, id, team)
	newTeam(t, "Dados", id)
	update := func(cookie *http.Cookie, id any, body map[string]any) *http.Response {
		return call(handler, http.MethodPut, fmt.Sprintf("/api/employees/%v", id), "10.0.0.1", cookie, body)
	}
	body = with(body, "teamId", team)

	requireStatus(t, update(leader, id, body), http.StatusForbidden)
	requireStatus(t, call(handler, http.MethodPost, "/api/employees", "10.0.0.1", leader, body), http.StatusForbidden)
	requireStatus(t, call(handler, http.MethodGet, "/api/employees/options", "10.0.0.1", leader, nil), http.StatusForbidden)
	requireStatus(t, update(admin, 9999, body), http.StatusNotFound)
	if got := errorCode(t, update(admin, id, with(body, "email", "modelo@empresa.example"))); got != "email_taken" {
		t.Fatalf("código %q", got)
	}

	// Sem feedback nem promoção, o cargo ainda pode ser corrigido.
	exec(t, `INSERT INTO positions (title, level, base_salary_cents) VALUES ('Dev', 'senior', 1)`)
	senior := count(t, `SELECT id FROM positions WHERE level = 'senior'`)
	body = with(body, "positionId", senior)
	requireStatus(t, update(admin, id, body), http.StatusNoContent)
	requireStatus(t, update(admin, id, body), http.StatusNoContent) // nada mudou: não audita
	if n := count(t, `SELECT count(*) FROM audit_log WHERE action = 'employee.updated' AND entity_id = $1
		AND details::text NOT LIKE '%Íris%' AND details::text NOT LIKE '%@%'
		AND details->'fields' = '["name", "email", "hireDate", "studyArea", "position"]'
		AND (details->'position'->>'to')::bigint = $2`, id, senior); n != 1 {
		t.Fatal("edição sem a auditoria esperada")
	}

	if err := insertReview(id, adminID, "2026-06-01", 4); err != nil {
		t.Fatal(err)
	}
	pleno := count(t, `SELECT id FROM positions WHERE level = 'pleno'`)
	if got := errorCode(t, update(admin, id, with(body, "positionId", pleno))); got != "position_locked" {
		t.Fatalf("código %q", got)
	}

	// Sair do time que lidera deixa só aquele time sem líder.
	requireStatus(t, update(admin, id, with(body, "teamId", nil)), http.StatusNoContent)
	if n := count(t, `SELECT count(*) FROM teams WHERE leader_id = $1 AND id <> $2`, id, team); n != 1 {
		t.Fatal("o outro time deveria manter o líder")
	}
	if n := count(t, `SELECT count(*) FROM teams WHERE id = $1 AND leader_id IS NULL`, team); n != 1 {
		t.Fatal("o time antigo deveria ficar sem líder")
	}
	if n := count(t, `SELECT count(*) FROM audit_log WHERE action = 'employee.updated'
		AND details->'teamsWithoutLeader' = jsonb_build_array($1::bigint)`, team); n != 1 {
		t.Fatal("a perda da liderança não foi auditada")
	}
}
