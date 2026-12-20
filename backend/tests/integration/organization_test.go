package integration

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
)

type structure struct {
	People, PeopleWithoutTeam int64
	Departments               []struct {
		ID        int64
		Name      string
		People    int64
		UpdatedAt *string
		Teams     []struct {
			ID      int64
			Name    string
			People  int64
			LedByMe bool
			Admin   *struct {
				Leader *struct {
					ID   int64
					Name string
				}
				UpdatedAt string
			}
		}
	}
	Positions []struct {
		Title  string
		Levels []struct {
			Level  string
			People int64
			Admin  *struct {
				ID, BaseSalaryCents int64
				UpdatedAt           string
			}
		}
	}
}

func getStructure(t *testing.T, handler http.Handler, cookie *http.Cookie) (s structure) {
	t.Helper()
	res := call(handler, http.MethodGet, "/api/organization", "10.0.0.1", cookie, nil)
	requireStatus(t, res, http.StatusOK)
	decode(t, res, &s)
	return s
}

// callAs devolve uma função que chama a API sempre com a mesma sessão.
func callAs(handler http.Handler, cookie *http.Cookie) func(method, path string, body any) *http.Response {
	return func(method, path string, body any) *http.Response {
		return call(handler, method, "/api"+path, "10.0.0.1", cookie, body)
	}
}

func requireCreated(t *testing.T, res *http.Response) int64 {
	t.Helper()
	requireStatus(t, res, http.StatusCreated)
	var created struct{ ID int64 }
	decode(t, res, &created)
	return created.ID
}

// seenAt devolve a versão atual de um item, como a tela a recebe.
func seenAt(t *testing.T, table string, id int64) string {
	t.Helper()
	var text string
	err := pool.QueryRow(context.Background(), fmt.Sprintf(
		`SELECT to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"') FROM %s WHERE id = $1`,
		pgx.Identifier{table}.Sanitize()), id).Scan(&text)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func TestOrganizationPermissions(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	leaderID, _, leader := loggedIn(t, handler, "ana@empresa.example")
	_, _, member := loggedIn(t, handler, "bia@empresa.example")
	team := newTeam(t, "Plataforma", leaderID)

	requireStatus(t, callAs(handler, leader)("GET", "/organization", nil), http.StatusOK)
	requireStatus(t, callAs(handler, member)("GET", "/organization", nil), http.StatusForbidden)
	requireStatus(t, callAs(handler, nil)("GET", "/organization", nil), http.StatusUnauthorized)
	for _, route := range []string{
		"POST /departments", "PUT /departments/1", "DELETE /departments/1",
		"POST /teams", fmt.Sprintf("PUT /teams/%d", team), fmt.Sprintf("DELETE /teams/%d", team),
		"POST /positions", "PUT /positions/1/salary", "DELETE /positions/1",
	} {
		method, path, _ := strings.Cut(route, " ")
		for name, want := range map[*http.Cookie]int{
			leader: http.StatusForbidden, member: http.StatusForbidden, nil: http.StatusUnauthorized,
		} {
			if res := callAs(handler, name)(method, path, map[string]any{}); res.StatusCode != want {
				t.Errorf("%s respondeu %d, esperado %d", route, res.StatusCode, want)
			}
		}
	}
	if n := count(t, `SELECT count(*) FROM audit_log WHERE entity IN ('department', 'team', 'position')`); n != 0 {
		t.Errorf("%d mudanças auditadas sem permissão", n)
	}
}

func TestOrganizationOverview(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, admin := loggedInAdmin(t, handler)
	leaderID, _, leader := loggedIn(t, handler, "ana@empresa.example")
	otherLeaderID, _ := newEmployee(t, "lider-dados@empresa.example")
	inactiveID, inactiveUser := newEmployee(t, "caio@empresa.example")
	newEmployee(t, "eva@empresa.example") // sem time
	team := newTeam(t, "Plataforma", leaderID)
	other := newTeam(t, "Dados", otherLeaderID)
	joinTeam(t, leaderID, team)
	joinTeam(t, inactiveID, team)
	joinTeam(t, otherLeaderID, other)
	exec(t, `UPDATE users SET is_active = false WHERE id = $1`, inactiveUser)
	exec(t, `INSERT INTO departments (name) VALUES ('Vazio')`)
	exec(t, `UPDATE positions SET base_salary_cents = 7654321`)

	for name, cookie := range map[string]*http.Cookie{"admin": admin, "líder": leader} {
		s := getStructure(t, handler, cookie)
		if s.People != 3 || s.PeopleWithoutTeam != 1 || len(s.Departments) != 2 {
			t.Fatalf("%s: totais %d, %d e %d departamentos", name, s.People, s.PeopleWithoutTeam, len(s.Departments))
		}
		first, empty := s.Departments[0], s.Departments[1]
		if first.Name != "Engenharia" || first.People != 2 || first.Teams[0].Name != "Dados" || first.Teams[1].People != 1 {
			t.Errorf("%s: departamento %+v", name, first)
		}
		if empty.Name != "Vazio" || empty.People != 0 || empty.Teams == nil {
			t.Errorf("%s: departamento vazio %+v", name, empty)
		}
		if level := s.Positions[0].Levels[0]; s.Positions[0].Title != "Dev" || level.Level != "pleno" || level.People != 3 {
			t.Errorf("%s: cargos %+v", name, s.Positions)
		}
		if isLeader := cookie == leader; first.Teams[1].LedByMe != isLeader || first.Teams[0].LedByMe {
			t.Errorf("%s: times liderados errados", name)
		}
	}

	s := getStructure(t, handler, admin)
	if got := s.Departments[0].Teams[0].Admin.Leader; got == nil || got.ID != otherLeaderID {
		t.Errorf("líder para o admin: %+v", got)
	}
	if got := s.Positions[0].Levels[0].Admin.BaseSalaryCents; got != 7654321 {
		t.Errorf("salário para o admin: %d", got)
	}
	// Para o líder, nem salário, nem nomes de pessoas, nem os campos de edição.
	body := readBody(t, callAs(handler, leader)("GET", "/organization", nil))
	for _, secret := range []string{"7654321", "alary", "admin", "eader", "updatedAt", "@empresa"} {
		if strings.Contains(body, secret) {
			t.Errorf("a resposta do líder traz %q: %s", secret, body)
		}
	}
}

func TestDepartments(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, cookie := loggedInAdmin(t, handler)
	admin := callAs(handler, cookie)
	create := func(name string) *http.Response { return admin("POST", "/departments", map[string]any{"name": name}) }

	id := requireCreated(t, create("  Gestão   de Pessoas "))
	if n := count(t, `SELECT count(*) FROM departments WHERE name = 'Gestão de Pessoas'`); n != 1 {
		t.Fatal("nome gravado com espaços sobrando")
	}
	requireError(t, create(" "), http.StatusUnprocessableEntity, "invalid_name")
	requireError(t, create("Gestão de\u200b Pessoas"), http.StatusUnprocessableEntity, "invalid_name")
	for _, name := range []string{"Gestão de Pessoas", "GESTÃO DE PESSOAS", "gestão\u00a0de  pessoas", "Gesta\u0303o de Pessoas"} {
		requireError(t, create(name), http.StatusConflict, "name_taken")
	}
	// Acentos diferenciam.
	accentID := requireCreated(t, create("Gestao de Pessoas"))

	rename := func(id any, name, seen string) *http.Response {
		return admin("PUT", fmt.Sprintf("/departments/%v", id), map[string]any{"name": name, "updatedAt": seen})
	}
	seen := seenAt(t, "departments", id)
	requireError(t, rename(accentID, "gestão de pessoas", seenAt(t, "departments", accentID)), http.StatusConflict, "name_taken")
	requireStatus(t, rename(id, "gestão de pessoas", seen), http.StatusNoContent) // só a grafia do próprio nome
	requireError(t, rename(id, "Outro", seen), http.StatusConflict, "stale")
	requireStatus(t, rename(id, "gestão de pessoas", seenAt(t, "departments", id)), http.StatusNoContent) // nada mudou
	requireError(t, rename(9999, "Outro", seen), http.StatusNotFound, "not_found")
	requireError(t, rename("abc", "Outro", seen), http.StatusNotFound, "not_found")

	remove := func(id any) *http.Response { return admin("DELETE", fmt.Sprintf("/departments/%v", id), nil) }
	requireCreated(t, admin("POST", "/teams", map[string]any{"name": "Folha", "departmentId": id, "leaderId": nil}))
	requireError(t, remove(id), http.StatusConflict, "in_use")
	requireStatus(t, remove(accentID), http.StatusNoContent)
	requireError(t, remove(accentID), http.StatusNotFound, "not_found")

	for action, want := range map[string]int{"created": 2, "updated": 1, "deleted": 1} {
		if n := count(t, `SELECT count(*) FROM audit_log WHERE action = 'department.' || $1
			AND actor_user_id IS NOT NULL AND details::text NOT ILIKE '%pessoas%'`, action); n != want {
			t.Errorf("department.%s auditado %d vezes, esperado %d", action, n, want)
		}
	}
}

func TestTeams(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, cookie := loggedInAdmin(t, handler)
	admin := callAs(handler, cookie)
	engineering := requireCreated(t, admin("POST", "/departments", map[string]any{"name": "Engenharia"}))
	product := requireCreated(t, admin("POST", "/departments", map[string]any{"name": "Produto"}))
	body := map[string]any{"name": "Dados", "departmentId": engineering, "leaderId": nil}

	team := requireCreated(t, admin("POST", "/teams", body))
	requireError(t, admin("POST", "/teams", with(body, "name", " dados ")), http.StatusConflict, "name_taken")
	requireError(t, admin("POST", "/teams", with(body, "departmentId", 9999)), http.StatusUnprocessableEntity, "unknown_option")
	requireError(t, admin("POST", "/teams", with(with(body, "name", "X"), "leaderId", 9999)), http.StatusUnprocessableEntity, "unknown_option")
	twin := requireCreated(t, admin("POST", "/teams", with(body, "departmentId", product))) // outro departamento

	update := func(id int64, body map[string]any) *http.Response {
		return admin("PUT", fmt.Sprintf("/teams/%d", id), with(body, "updatedAt", seenAt(t, "teams", id)))
	}
	requireError(t, update(team, with(body, "departmentId", product)), http.StatusConflict, "name_taken")
	requireError(t, update(team, with(body, "departmentId", 9999)), http.StatusUnprocessableEntity, "unknown_option")
	requireStatus(t, update(team, with(with(body, "departmentId", product), "name", "Análises")), http.StatusNoContent)
	if n := count(t, `SELECT count(*) FROM audit_log WHERE action = 'team.updated' AND entity_id = $1
		AND details = jsonb_build_object('fields', '["name", "department"]'::jsonb,
			'department', jsonb_build_object('from', $2::bigint, 'to', $3::bigint))`, team, engineering, product); n != 1 {
		t.Error("mudança de departamento sem a auditoria esperada")
	}

	// Um time com pessoas não é excluído, nem quando todas estão desativadas.
	personID, userID := newEmployee(t, "ana@empresa.example")
	joinTeam(t, personID, team)
	exec(t, `UPDATE users SET is_active = false WHERE id = $1`, userID)
	remove := func(id int64) *http.Response { return admin("DELETE", fmt.Sprintf("/teams/%d", id), nil) }
	requireError(t, remove(team), http.StatusConflict, "in_use")
	if n := count(t, `SELECT count(*) FROM employees WHERE team_id = $1`, team); n != 1 {
		t.Fatal("a pessoa saiu do time")
	}
	requireStatus(t, remove(twin), http.StatusNoContent)
	requireError(t, remove(twin), http.StatusNotFound, "not_found")
}

func TestChangingTheLeaderChangesAccessAtOnce(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, cookie := loggedInAdmin(t, handler)
	admin := callAs(handler, cookie)
	oldID, _, oldLeader := loggedIn(t, handler, "ana@empresa.example")
	newID, newUser, newLeader := loggedIn(t, handler, "bia@empresa.example")
	memberID, _ := newEmployee(t, "caio@empresa.example")
	inactiveID, inactiveUser := newEmployee(t, "davi@empresa.example")
	oldHire(t)
	exec(t, `UPDATE users SET is_active = false WHERE id = $1`, inactiveUser)
	team := newTeam(t, "Plataforma", oldID)
	department := count(t, `SELECT id FROM departments`)
	joinTeam(t, memberID, team)
	setLeader := func(team int64, name string, leader any) *http.Response {
		return admin("PUT", fmt.Sprintf("/teams/%d", team), map[string]any{
			"name": name, "departmentId": department, "leaderId": leader, "updatedAt": seenAt(t, "teams", team),
		})
	}

	requireError(t, setLeader(team, "Plataforma", inactiveID), http.StatusUnprocessableEntity, "invalid_leader")
	requireStatus(t, getEmployee(handler, newLeader, memberID), http.StatusForbidden)

	// A pessoa nova nem precisa ser do time.
	requireStatus(t, setLeader(team, "Plataforma", newID), http.StatusNoContent)
	requireStatus(t, getEmployee(handler, newLeader, memberID), http.StatusOK)
	requireStatus(t, getEmployee(handler, oldLeader, memberID), http.StatusForbidden)
	requireStatus(t, createReview(handler, oldLeader, memberID, validReview()), http.StatusForbidden)
	requireStatus(t, createReview(handler, newLeader, memberID, validReview()), http.StatusCreated)
	if n := count(t, `SELECT count(*) FROM audit_log WHERE action = 'team.updated' AND details->'fields' = '["leader"]'
		AND details->'leader' = jsonb_build_object('from', $1::bigint, 'to', $2::bigint)`, oldID, newID); n != 1 {
		t.Error("troca de líder sem a auditoria esperada")
	}

	// A mesma pessoa lidera mais de um time.
	requireCreated(t, admin("POST", "/teams", map[string]any{"name": "Dados", "departmentId": department, "leaderId": newID}))
	if n := count(t, `SELECT count(*) FROM teams WHERE leader_id = $1`, newID); n != 2 {
		t.Errorf("lidera %d times, esperado 2", n)
	}

	// Desativar o líder muda a versão: quem estava com o time aberto não devolve a liderança.
	seen := seenAt(t, "teams", team)
	requireStatus(t, changeAccount(handler, cookie, newUser, "deactivate"), http.StatusNoContent)
	requireError(t, admin("PUT", fmt.Sprintf("/teams/%d", team), map[string]any{
		"name": "Novo nome", "departmentId": department, "leaderId": newID, "updatedAt": seen,
	}), http.StatusConflict, "stale")

	requireStatus(t, setLeader(team, "Plataforma", oldID), http.StatusNoContent)
	requireStatus(t, setLeader(team, "Plataforma", nil), http.StatusNoContent)
	requireStatus(t, getEmployee(handler, oldLeader, memberID), http.StatusForbidden)
}

func TestPositions(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, cookie := loggedInAdmin(t, handler)
	admin := callAs(handler, cookie)
	body := map[string]any{"title": "Analista de Dados", "level": "junior", "baseSalaryCents": 7654321}
	for want, invalid := range map[string]map[string]any{
		"invalid_name":   with(body, "title", ""),
		"invalid_level":  with(body, "level", "estagio"),
		"invalid_salary": with(body, "baseSalaryCents", 0),
		"invalid_json":   with(body, "baseSalaryCents", 10.5),
	} {
		if got := errorCode(t, admin("POST", "/positions", invalid)); got != want {
			t.Errorf("código %q, esperado %q", got, want)
		}
	}
	id := requireCreated(t, admin("POST", "/positions", body))
	requireError(t, admin("POST", "/positions", with(body, "title", "ANALISTA de  dados")), http.StatusConflict, "position_taken")
	// O nível novo usa a grafia do cargo que já existe.
	pleno := requireCreated(t, admin("POST", "/positions", with(with(body, "title", "analista de dados"), "level", "pleno")))
	if s := getStructure(t, handler, cookie); len(s.Positions) != 1 || len(s.Positions[0].Levels) != 2 {
		t.Errorf("o cargo se dividiu em dois: %+v", s.Positions)
	}

	salary := func(cents int64, seen string) *http.Response {
		return admin("PUT", fmt.Sprintf("/positions/%d/salary", id), map[string]any{"baseSalaryCents": cents, "updatedAt": seen})
	}
	seen := seenAt(t, "positions", id)
	requireError(t, salary(-1, seen), http.StatusUnprocessableEntity, "invalid_salary")
	requireStatus(t, salary(8765432, seen), http.StatusNoContent)
	requireError(t, salary(1, seen), http.StatusConflict, "stale")
	if n := count(t, `SELECT base_salary_cents FROM positions WHERE id = $1`, id); n != 8765432 {
		t.Errorf("remuneração gravada: %d", n)
	}
	if n := count(t, `SELECT count(*) FROM audit_log WHERE action = 'position.updated' AND entity_id = $1
		AND details = '{"fields": ["baseSalary"]}'`, id); n != 1 {
		t.Error("mudança de remuneração sem a auditoria esperada")
	}
	if n := count(t, `SELECT count(*) FROM audit_log WHERE details::text ~ '7654321|8765432'`); n != 0 {
		t.Error("a auditoria guardou um salário")
	}

	// Um cargo que ficou na trajetória de alguém não é excluído, mesmo sem ninguém nele agora.
	personID, _ := newEmployee(t, "ana@empresa.example")
	current := count(t, `SELECT position_id FROM employees WHERE id = $1`, personID)
	promote(t, personID, id, int64(current), "2026-02-02")
	remove := func(id int64) *http.Response { return admin("DELETE", fmt.Sprintf("/positions/%d", id), nil) }
	requireError(t, remove(id), http.StatusConflict, "in_use")
	requireError(t, remove(int64(current)), http.StatusConflict, "in_use")
	requireStatus(t, remove(pleno), http.StatusNoContent)
}

// together faz as chamadas ao mesmo tempo e conta as respostas por status.
func together(calls ...func() *http.Response) map[int]int {
	codes := make([]int, len(calls))
	var wg sync.WaitGroup
	for i, run := range calls {
		wg.Go(func() { codes[i] = run().StatusCode })
	}
	wg.Wait()
	result := map[int]int{}
	for _, code := range codes {
		result[code]++
	}
	return result
}

func TestSimultaneousChangesToTheOrganization(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	_, cookie := loggedInAdmin(t, handler)
	admin := callAs(handler, cookie)
	leaderID, leaderUser := newEmployee(t, "ana@empresa.example")
	position := count(t, `SELECT id FROM positions`)

	for round := range 20 {
		name := fmt.Sprintf("Área %d", round)
		createDepartment := func(name string) func() *http.Response {
			return func() *http.Response { return admin("POST", "/departments", map[string]any{"name": name}) }
		}
		got := together(createDepartment(name), createDepartment(strings.ToUpper(name)), createDepartment(name+" "))
		if got[http.StatusCreated] != 1 || got[http.StatusConflict] != 2 {
			t.Fatalf("nomes iguais ao mesmo tempo: %v", got)
		}
		department := int64(count(t, `SELECT id FROM departments WHERE name_key(name) = name_key($1)`, name))

		createLevel := func(title, level string) func() *http.Response {
			return func() *http.Response {
				return admin("POST", "/positions", map[string]any{"title": title, "level": level, "baseSalaryCents": 100})
			}
		}
		got = together(createLevel(name, "junior"), createLevel(strings.ToUpper(name), "pleno"))
		if n := count(t, `SELECT count(DISTINCT title) FROM positions WHERE name_key(title) = name_key($1)`, name); got[http.StatusCreated] != 2 || n != 1 {
			t.Fatalf("níveis ao mesmo tempo: %v, com %d grafias", got, n)
		}

		team := requireCreated(t, admin("POST", "/teams", map[string]any{"name": "Time", "departmentId": department, "leaderId": nil}))
		seen := seenAt(t, "teams", team)
		save := func(name string, leader any) func() *http.Response {
			return func() *http.Response {
				return admin("PUT", fmt.Sprintf("/teams/%d", team), map[string]any{
					"name": name, "departmentId": department, "leaderId": leader, "updatedAt": seen,
				})
			}
		}
		got = together(save("Time A", nil), save("Time B", nil))
		if got[http.StatusNoContent] != 1 || got[http.StatusConflict] != 1 {
			t.Fatalf("edições ao mesmo tempo: %v", got)
		}

		// Uma conta desativada nunca termina como líder, seja qual for a ordem.
		seen = seenAt(t, "teams", team)
		got = together(save("Time C", leaderID), func() *http.Response {
			return changeAccount(handler, cookie, leaderUser, "deactivate")
		})
		if n := count(t, `SELECT count(*) FROM teams WHERE leader_id IS NOT NULL`); n != 0 {
			t.Fatalf("conta desativada ficou como líder: %v", got)
		}
		exec(t, `UPDATE users SET is_active = true WHERE id = $1`, leaderUser)

		// Editar o cadastro e virar líder ao mesmo tempo não trava uma operação na outra.
		seen = seenAt(t, "teams", team)
		got = together(save("Time D", leaderID), func() *http.Response {
			return admin("PUT", fmt.Sprintf("/employees/%d", leaderID), map[string]any{
				"name": "Ana", "email": fmt.Sprintf("ana%d@empresa.example", round), "hireDate": "2026-01-10",
				"teamId": nil, "positionId": position, "studyArea": "", "specialization": "",
			})
		})
		if got[http.StatusNoContent] != 2 {
			t.Fatalf("cadastro e liderança ao mesmo tempo: %v", got)
		}

		// Entrar no time enquanto ele é excluído: ou a pessoa entra, ou o time some, nunca os dois.
		exec(t, `UPDATE employees SET team_id = NULL`)
		together(
			func() *http.Response { return admin("DELETE", fmt.Sprintf("/teams/%d", team), nil) },
			func() *http.Response {
				return admin("PUT", fmt.Sprintf("/employees/%d", leaderID), map[string]any{
					"name": "Ana", "email": fmt.Sprintf("ana%d@empresa.example", round), "hireDate": "2026-01-10",
					"teamId": team, "positionId": position, "studyArea": "", "specialization": "",
				})
			},
		)
		teams := count(t, `SELECT count(*) FROM teams WHERE id = $1`, team)
		members := count(t, `SELECT count(*) FROM employees WHERE team_id = $1`, team)
		if teams != members {
			t.Fatalf("time excluído com gente entrando: %d time, %d pessoa", teams, members)
		}
		exec(t, `UPDATE employees SET team_id = NULL`)
		exec(t, `UPDATE teams SET leader_id = NULL`)
	}
}
