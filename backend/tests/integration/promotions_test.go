package integration

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

// insertPromotion grava uma promoção direto no banco, como os dados antigos, registrada por outra
// conta. A remuneração nova nunca fica abaixo da anterior, como o banco exige.
const insertPromotion = `INSERT INTO promotions (employee_id, old_position_id, new_position_id, effective_date,
		justification, promoted_by_user_id, old_salary_cents, new_salary_cents)
	SELECT $1::bigint, o.id, n.id, $4::text::date, $5::text,
		(SELECT u.id FROM users u WHERE u.id <> (SELECT user_id FROM employees WHERE id = $1::bigint) ORDER BY u.id LIMIT 1),
		o.base_salary_cents, GREATEST(o.base_salary_cents, n.base_salary_cents)
	FROM positions o, positions n
	WHERE o.id = $2::bigint AND n.id = $3::bigint`

func currentPosition(t *testing.T, employeeID int64) int64 {
	t.Helper()
	return int64(count(t, `SELECT position_id FROM employees WHERE id = $1`, employeeID))
}

func requireConstraint(t *testing.T, err error, name string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.ConstraintName != name {
		t.Fatalf("esperava a restrição %s, recebi %v", name, err)
	}
}

func positionWithSalary(t *testing.T, title, level string, cents int64) (id int64) {
	t.Helper()
	err := pool.QueryRow(context.Background(), `INSERT INTO positions (title, level, base_salary_cents)
		VALUES ($1, $2::text::position_level, $3) RETURNING id`, title, level, cents).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

type evaluationView struct {
	Current struct {
		ID, BaseSalaryCents int64
		UpdatedAt           string
		Since, LevelSince   string
	}
	Options []struct {
		ID, BaseSalaryCents int64
		Title, Level, Kind  string
		UpdatedAt           string
	}
	DateWindow *struct{ MinDate, MaxDate string }
	Evidence   struct {
		ReviewCount, RecordedReviews, LateGaps int
		AverageScore                           *float64
		Trend                                  struct{ Kind string }
		Missing                                []string
	}
}

func evaluate(t *testing.T, handler http.Handler, cookie *http.Cookie, employeeID int64) (e evaluationView) {
	t.Helper()
	res := call(handler, http.MethodGet, fmt.Sprintf("/api/employees/%d/promotion", employeeID), "10.0.0.1", cookie, nil)
	requireStatus(t, res, http.StatusOK)
	decode(t, res, &e)
	return e
}

// promotionBody monta o registro com o que a tela recebeu na avaliação.
func promotionBody(e evaluationView, positionID int64, date string) map[string]any {
	body := map[string]any{
		"positionId": positionID, "effectiveDate": date, "justification": "Liderou a migração de pagamentos",
		"currentPositionId": e.Current.ID, "currentUpdatedAt": e.Current.UpdatedAt,
	}
	for _, option := range e.Options {
		if option.ID == positionID {
			body["proposedUpdatedAt"] = option.UpdatedAt
		}
	}
	return body
}

func postPromotion(handler http.Handler, cookie *http.Cookie, employeeID int64, body map[string]any) *http.Response {
	return call(handler, http.MethodPost, fmt.Sprintf("/api/employees/%d/promotions", employeeID), "10.0.0.1", cookie, body)
}

func cancelPromotion(handler http.Handler, cookie *http.Cookie, promotionID int64, reason string) *http.Response {
	return call(handler, http.MethodPost, fmt.Sprintf("/api/promotions/%d/cancel", promotionID), "10.0.0.1", cookie,
		map[string]string{"reason": reason})
}

// promotionSetup cria uma pessoa em Dev pleno, de um time liderado por outra, e os cargos possíveis.
type promotionSetup struct {
	adminID                        int64
	admin, leader, person          *http.Cookie
	personID, personUserID         int64
	pleno, senior, specialist      int64
	lateral, junior, cheaperSenior int64
}

func newPromotionSetup(t *testing.T, handler http.Handler) (s promotionSetup) {
	t.Helper()
	s.adminID, s.admin = loggedInAdmin(t, handler)
	leaderID, _, leader := loggedIn(t, handler, "lider@empresa.example")
	s.leader = leader
	s.personID, s.personUserID, s.person = loggedIn(t, handler, "ana@empresa.example")
	joinTeam(t, s.personID, newTeam(t, "Plataforma", leaderID))
	oldHire(t)
	s.pleno = currentPosition(t, s.personID) // Dev pleno, R$ 9.800,00
	s.senior = positionWithSalary(t, "Dev", "senior", 1540000)
	s.specialist = positionWithSalary(t, "Dev", "specialist", 2100000)
	s.lateral = positionWithSalary(t, "Dados", "pleno", 980000)
	s.junior = positionWithSalary(t, "Dev", "junior", 1200000)
	s.cheaperSenior = positionWithSalary(t, "Suporte", "senior", 900000)
	return s
}

func TestPromotionRoutesAreAdminOnly(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	s := newPromotionSetup(t, handler)
	e := evaluate(t, handler, s.admin, s.personID)
	body := promotionBody(e, s.senior, dayAgo(0))

	for name, cookie := range map[string]*http.Cookie{"líder": s.leader, "colaborador": s.person} {
		paths := []*http.Response{
			call(handler, http.MethodGet, fmt.Sprintf("/api/employees/%d/promotion", s.personID), "10.0.0.1", cookie, nil),
			postPromotion(handler, cookie, s.personID, body),
			cancelPromotion(handler, cookie, 1, "engano"),
		}
		for _, res := range paths {
			if res.StatusCode != http.StatusForbidden {
				t.Errorf("%s recebeu %d", name, res.StatusCode)
			}
		}
	}
	requireStatus(t, postPromotion(handler, nil, s.personID, body), http.StatusUnauthorized)
	if count(t, `SELECT count(*) FROM promotions`) != 0 {
		t.Fatal("uma promoção foi gravada sem administrador")
	}
}

func TestEvaluationComparesAndShowsEvidence(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	s := newPromotionSetup(t, handler)
	// Subiu de júnior para pleno há 400 dias. A nota 1 é do dia da promoção: conta no nível anterior.
	exec(t, insertPromotion, s.personID, s.junior, s.pleno, dayAgo(400), "Primeira promoção")
	for days, score := range map[int]int{400: 1, 200: 4, 20: 5} {
		if err := insertReview(s.personID, s.adminID, dayAgo(days), score); err != nil {
			t.Fatal(err)
		}
	}

	e := evaluate(t, handler, s.admin, s.personID)
	if e.Current.ID != s.pleno || e.Current.BaseSalaryCents != 980000 || e.Current.Since != dayAgo(400) ||
		e.Current.LevelSince != dayAgo(400) {
		t.Errorf("cargo atual: %+v", e.Current)
	}
	kinds := map[int64]string{}
	for _, option := range e.Options {
		kinds[option.ID] = option.Kind
	}
	want := map[int64]string{s.senior: "next", s.specialist: "skip", s.lateral: "lateral"}
	if fmt.Sprint(kinds) != fmt.Sprint(want) {
		t.Errorf("opções %v, esperava %v (sem o atual, o nível abaixo e a remuneração menor)", kinds, want)
	}
	if e.DateWindow == nil || e.DateWindow.MinDate != dayAgo(30) || e.DateWindow.MaxDate != dayAgo(0) {
		t.Errorf("datas: %+v", e.DateWindow)
	}
	ev := e.Evidence
	if ev.ReviewCount != 2 || ev.AverageScore == nil || *ev.AverageScore != 4.5 || ev.Trend.Kind != "up" ||
		ev.RecordedReviews != 3 || ev.LateGaps != 1 || len(ev.Missing) != 0 {
		t.Errorf("evidências: %+v", ev)
	}
}

func TestEvaluationWithoutFeedback(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	s := newPromotionSetup(t, handler)
	ev := evaluate(t, handler, s.admin, s.personID).Evidence
	if ev.ReviewCount != 0 || ev.AverageScore != nil || ev.Trend.Kind != "none" ||
		strings.Join(ev.Missing, ",") != "average,reviews" {
		t.Errorf("evidências: %+v", ev)
	}
}

func TestPromotionUpdatesPositionAndCareer(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	s := newPromotionSetup(t, handler)
	e := evaluate(t, handler, s.admin, s.personID)
	id := requireCreated(t, postPromotion(handler, s.admin, s.personID, promotionBody(e, s.senior, dayAgo(3))))
	if currentPosition(t, s.personID) != s.senior {
		t.Fatal("o cargo não mudou")
	}

	// A auditoria guarda ids, sem salário nem justificativa.
	var details string
	if err := pool.QueryRow(context.Background(), `SELECT details::text FROM audit_log
		WHERE action = 'promotion.created' AND entity_id = $1`, id).Scan(&details); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(details, fmt.Sprintf(`"employeeId": %d`, s.personID)) ||
		strings.Contains(details, "1540000") || strings.Contains(details, "Liderou") {
		t.Errorf("auditoria: %s", details)
	}

	var profile struct {
		Title, Level string
		Career       []struct {
			Title, Level, Since, Justification string
			Promotion                          *struct {
				PromotionID                    int64
				PromotedBy                     *string
				OldSalaryCents, NewSalaryCents *int64
				CancelUntil                    *string
			}
		}
	}
	decode(t, getEmployee(handler, s.admin, s.personID), &profile)
	step := profile.Career[0]
	if profile.Level != "senior" || step.Level != "senior" || step.Since != dayAgo(3) || step.Promotion == nil ||
		step.Promotion.PromotionID != id || *step.Promotion.PromotedBy != "Administração" ||
		*step.Promotion.OldSalaryCents != 980000 || *step.Promotion.NewSalaryCents != 1540000 ||
		step.Promotion.CancelUntil == nil || len(profile.Career) != 2 {
		t.Errorf("perfil para o administrador: %+v", profile)
	}

	// O líder lê a justificativa, mas não recebe os dados da promoção nem salários.
	body := readBody(t, getEmployee(handler, s.leader, s.personID))
	if !strings.Contains(body, "Liderou") || strings.Contains(body, `"promotion"`) || strings.Contains(body, "Salary") {
		t.Errorf("perfil para o líder: %s", body)
	}

	// A pessoa vê o cargo e a remuneração novos na hora, sem a justificativa nem quem registrou.
	body = readBody(t, getMe(handler, s.person))
	if !strings.Contains(body, `"level":"senior"`) || !strings.Contains(body, `"baseSalaryCents":1540000`) ||
		strings.Contains(body, "Liderou") || strings.Contains(body, `"promotion"`) {
		t.Errorf("Meu espaço: %s", body)
	}

	// Organização conta a pessoa no cargo novo, e o cargo usado não pode ser excluído.
	for _, p := range getStructure(t, handler, s.admin).Positions {
		for _, level := range p.Levels {
			if p.Title == "Dev" && level.Level == "senior" && level.People != 1 {
				t.Errorf("Organização: %d pessoas em Dev sênior", level.People)
			}
		}
	}
	requireError(t, call(handler, http.MethodDelete, fmt.Sprintf("/api/positions/%d", s.senior),
		"10.0.0.1", s.admin, nil), http.StatusConflict, "in_use")
}

func TestHireDateStaysBeforeTheFirstPromotion(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	s := newPromotionSetup(t, handler)
	e := evaluate(t, handler, s.admin, s.personID)
	requireCreated(t, postPromotion(handler, s.admin, s.personID, promotionBody(e, s.senior, dayAgo(3))))

	body := map[string]any{
		"name": "ana@empresa.example", "email": "ana@empresa.example", "hireDate": dayAgo(3),
		"teamId": count(t, `SELECT id FROM teams`), "positionId": s.senior, "studyArea": "", "specialization": "",
	}
	res := call(handler, http.MethodPut, fmt.Sprintf("/api/employees/%d", s.personID), "10.0.0.1", s.admin, body)
	requireError(t, res, http.StatusUnprocessableEntity, "invalid_hire_date")
	body["hireDate"] = dayAgo(4)
	res = call(handler, http.MethodPut, fmt.Sprintf("/api/employees/%d", s.personID), "10.0.0.1", s.admin, body)
	requireStatus(t, res, http.StatusNoContent)
}

func TestInvalidPromotions(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	s := newPromotionSetup(t, handler)
	e := evaluate(t, handler, s.admin, s.personID)
	valid := promotionBody(e, s.senior, dayAgo(0))
	post := func(body map[string]any) *http.Response { return postPromotion(handler, s.admin, s.personID, body) }

	for _, tt := range []struct {
		name string
		body map[string]any
		code string
	}{
		{"sem justificativa", with(valid, "justification", "  \u200b "), "invalid_justification"},
		{"justificativa longa", with(valid, "justification", strings.Repeat("a", 4001)), "invalid_justification"},
		{"data inválida", with(valid, "effectiveDate", "31/12/2026"), "invalid_date"},
		{"data futura", with(valid, "effectiveDate", dayAgo(-1)), "invalid_date"},
		{"mais de 30 dias atrás", with(valid, "effectiveDate", dayAgo(31)), "invalid_date"},
		{"nível abaixo", with(valid, "positionId", s.junior), "invalid_position"},
		{"remuneração menor", with(valid, "positionId", s.cheaperSenior), "invalid_position"},
		{"o mesmo cargo", with(valid, "positionId", s.pleno), "invalid_position"},
		{"cargo inexistente", with(valid, "positionId", 999999), "invalid_position"},
	} {
		body := tt.body
		if id, ok := body["positionId"].(int64); ok && id != s.senior {
			body = with(body, "proposedUpdatedAt", seenAt(t, "positions", id))
		}
		res := post(body)
		if got := errorCode(t, res); got != tt.code {
			t.Errorf("%s: %d %q", tt.name, res.StatusCode, got)
		}
	}

	requireError(t, post(with(valid, "currentPositionId", s.lateral)), http.StatusConflict, "stale")
	exec(t, `UPDATE positions SET base_salary_cents = 1600000 WHERE id = $1`, s.senior)
	requireError(t, post(valid), http.StatusConflict, "stale")
	if count(t, `SELECT count(*) FROM promotions`) != 0 {
		t.Fatal("uma promoção inválida foi gravada")
	}
}

func TestNobodyPromotesThemselvesOrInactiveAccounts(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	s := newPromotionSetup(t, handler)
	e := evaluate(t, handler, s.admin, s.personID)
	body := promotionBody(e, s.senior, dayAgo(0))

	exec(t, `UPDATE users SET role = 'admin' WHERE id = $1`, s.personUserID)
	res := call(handler, http.MethodGet, fmt.Sprintf("/api/employees/%d/promotion", s.personID), "10.0.0.1", s.person, nil)
	requireError(t, res, http.StatusForbidden, "self_promotion")
	requireError(t, postPromotion(handler, s.person, s.personID, body), http.StatusForbidden, "self_promotion")
	var profile struct{ Admin struct{ CanPromote bool } }
	decode(t, getEmployee(handler, s.person, s.personID), &profile)
	if profile.Admin.CanPromote {
		t.Error("o próprio perfil oferece a promoção")
	}

	exec(t, `UPDATE users SET is_active = false WHERE id = $1`, s.personUserID)
	res = call(handler, http.MethodGet, fmt.Sprintf("/api/employees/%d/promotion", s.personID), "10.0.0.1", s.admin, nil)
	requireError(t, res, http.StatusConflict, "employee_inactive")
	requireError(t, postPromotion(handler, s.admin, s.personID, body), http.StatusConflict, "employee_inactive")

	// Admitida hoje: ainda não há data de vigência possível.
	exec(t, `UPDATE users SET is_active = true WHERE id = $1`, s.personUserID)
	exec(t, `UPDATE employees SET hire_date = $2::text::date WHERE id = $1`, s.personID, dayAgo(0))
	if evaluate(t, handler, s.admin, s.personID).DateWindow != nil {
		t.Error("deveria não haver data")
	}
	requireError(t, postPromotion(handler, s.admin, s.personID, body), http.StatusConflict, "no_date")
}

func TestDatabaseProtectsPromotions(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	s := newPromotionSetup(t, handler)
	ctx := context.Background()
	insert := `INSERT INTO promotions (employee_id, old_position_id, new_position_id, effective_date,
		justification, promoted_by_user_id, old_salary_cents, new_salary_cents)
		VALUES ($1, $2, $3, CURRENT_DATE, $4, $5, $6, $7)`

	_, err := pool.Exec(ctx, insert, s.personID, s.pleno, s.senior, "x", s.personUserID, 1, 2)
	requireConstraint(t, err, "promotion_is_not_self_promotion")
	_, err = pool.Exec(ctx, insert, s.personID, s.pleno, s.junior, "x", s.adminID, 1, 2)
	requireConstraint(t, err, "promotion_does_not_lower_level")
	for _, args := range [][]any{
		{"x", nil, 1, 2}, {"x", s.adminID, 2, 1}, {" ", s.adminID, 1, 2}, {"x", s.adminID, nil, 2},
	} {
		_, err = pool.Exec(ctx, insert, append([]any{s.personID, s.pleno, s.senior}, args...)...)
		requireConstraint(t, err, "promotions_record_is_complete")
	}
}

func TestSimultaneousPromotions(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	s := newPromotionSetup(t, handler)
	_, _, second := loggedIn(t, handler, "outra-admin@empresa.example")
	exec(t, `UPDATE users SET role = 'admin' WHERE email = 'outra-admin@empresa.example'`)
	e := evaluate(t, handler, s.admin, s.personID)

	got := together(
		func() *http.Response {
			return postPromotion(handler, s.admin, s.personID, promotionBody(e, s.senior, dayAgo(0)))
		},
		func() *http.Response {
			return postPromotion(handler, second, s.personID, promotionBody(e, s.lateral, dayAgo(0)))
		},
	)
	if got[http.StatusCreated] != 1 || got[http.StatusConflict] != 1 {
		t.Errorf("respostas: %v", got)
	}
	// O mesmo registro enviado duas vezes não vira duas promoções.
	again := promotionBody(e, s.senior, dayAgo(0))
	requireError(t, postPromotion(handler, s.admin, s.personID, again), http.StatusConflict, "stale")
	if count(t, `SELECT count(*) FROM promotions`) != 1 {
		t.Fatal("mais de uma promoção gravada")
	}
}

func TestCancelPromotion(t *testing.T) {
	reset(t)
	_, handler := newAccounts(t)
	s := newPromotionSetup(t, handler)
	first := requireCreated(t, postPromotion(handler, s.admin, s.personID,
		promotionBody(evaluate(t, handler, s.admin, s.personID), s.senior, dayAgo(10))))
	second := requireCreated(t, postPromotion(handler, s.admin, s.personID,
		promotionBody(evaluate(t, handler, s.admin, s.personID), s.specialist, dayAgo(5))))

	requireError(t, cancelPromotion(handler, s.admin, first, "engano"), http.StatusConflict, "not_cancelable")
	requireError(t, cancelPromotion(handler, s.admin, second, " "), http.StatusUnprocessableEntity, "invalid_reason")
	requireError(t, cancelPromotion(handler, s.admin, 999999, "engano"), http.StatusNotFound, "promotion_not_found")
	requireStatus(t, cancelPromotion(handler, s.admin, second, "Cargo escolhido por engano"), http.StatusNoContent)
	requireError(t, cancelPromotion(handler, s.admin, second, "de novo"), http.StatusConflict, "not_cancelable")

	if currentPosition(t, s.personID) != s.senior {
		t.Fatal("o cargo anterior não voltou")
	}
	if count(t, `SELECT count(*) FROM promotions`) != 2 || count(t, `SELECT count(*) FROM promotion_cancellations`) != 1 ||
		count(t, `SELECT count(*) FROM audit_log WHERE action = 'promotion.cancelled' AND entity_id = $1`, second) != 1 {
		t.Fatal("a anulação deveria ficar registrada ao lado da promoção")
	}
	body := readBody(t, getMe(handler, s.person))
	if strings.Contains(body, "specialist") || !strings.Contains(body, `"level":"senior"`) {
		t.Errorf("Meu espaço depois da anulação: %s", body)
	}

	// A primeira passa a ser a última e pode ser anulada, até 30 dias depois do registro.
	exec(t, `UPDATE promotions SET created_at = now() - interval '31 days' WHERE id = $1`, first)
	var profile struct {
		Career []struct {
			Promotion *struct{ CancelUntil *string }
		}
	}
	decode(t, getEmployee(handler, s.admin, s.personID), &profile)
	if len(profile.Career) != 2 || profile.Career[0].Promotion.CancelUntil != nil {
		t.Errorf("trajetória: %+v", profile)
	}
	requireError(t, cancelPromotion(handler, s.admin, first, "engano"), http.StatusConflict, "not_cancelable")
}
