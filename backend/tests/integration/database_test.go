// Package integration testa as regras que dependem do PostgreSQL real.
package integration

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"internaljobsite/internal/platform/database"
	"internaljobsite/internal/reviews"
	"internaljobsite/internal/seed"
)

var pool *pgxpool.Pool

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		if os.Getenv("CI") != "" {
			fmt.Fprintln(os.Stderr, "TEST_DATABASE_URL é obrigatória no CI")
			return 1
		}
		fmt.Println("TEST_DATABASE_URL não definida: testes de integração ignorados")
		return 0
	}

	ctx := context.Background()
	p, err := database.Connect(ctx, url)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer p.Close()

	if err := database.Migrate(ctx, p); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	pool = p
	return m.Run()
}

var today = time.Date(2026, 11, 17, 0, 0, 0, 0, time.UTC)

func reset(t *testing.T) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `TRUNCATE users, departments, teams, positions,
		employees, performance_reviews, promotions, sessions, login_attempts, audit_log RESTART IDENTITY CASCADE`)
	if err != nil {
		t.Fatal(err)
	}
}

func requireCode(t *testing.T, err error, code string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != code {
		t.Fatalf("esperava erro %s do PostgreSQL, recebi %v", code, err)
	}
}

// newEmployee cria um usuário com cadastro de colaborador e devolve os dois ids.
func newEmployee(t *testing.T, email string) (employeeID, userID int64) {
	t.Helper()
	ctx := context.Background()

	var positionID int64
	err := pool.QueryRow(ctx, `INSERT INTO positions (title, level, base_salary_cents)
		VALUES ('Dev', 'pleno', 980000)
		ON CONFLICT (title, level) DO UPDATE SET title = EXCLUDED.title
		RETURNING id`).Scan(&positionID)
	if err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email) VALUES ($1) RETURNING id`, email).
		Scan(&userID); err != nil {
		t.Fatal(err)
	}
	err = pool.QueryRow(ctx, `INSERT INTO employees (user_id, position_id, full_name, hire_date)
		VALUES ($1, $2, $3, '2026-01-10') RETURNING id`, userID, positionID, email).Scan(&employeeID)
	if err != nil {
		t.Fatal(err)
	}
	return employeeID, userID
}

// newAdmin cria um administrador sem cadastro de colaborador.
func newAdmin(t *testing.T, email string) int64 {
	t.Helper()
	var userID int64
	err := pool.QueryRow(context.Background(),
		`INSERT INTO users (email, role) VALUES ($1, 'admin') RETURNING id`, email).Scan(&userID)
	if err != nil {
		t.Fatal(err)
	}
	return userID
}

func insertReview(employeeID, reviewerUserID int64, date string, score int) error {
	_, err := pool.Exec(context.Background(), `INSERT INTO performance_reviews
		(employee_id, reviewer_user_id, review_date, score, deliveries)
		VALUES ($1, $2, $3, $4, 'x')`, employeeID, reviewerUserID, date, score)
	return err
}

func TestReviewScoreMustBeBetween1And5(t *testing.T) {
	reset(t)
	employee, _ := newEmployee(t, "pessoa@empresa.example")
	_, leader := newEmployee(t, "lider@empresa.example")

	requireCode(t, insertReview(employee, leader, "2026-06-01", 6), "23514")
}

func TestNobodyReviewsThemselves(t *testing.T) {
	reset(t)
	employee, user := newEmployee(t, "pessoa@empresa.example")

	requireCode(t, insertReview(employee, user, "2026-06-01", 5), "23514")
}

func TestAdminWithoutEmployeeRecordCanReview(t *testing.T) {
	reset(t)
	employee, _ := newEmployee(t, "pessoa@empresa.example")
	admin := newAdmin(t, "admin@empresa.example")

	if err := insertReview(employee, admin, "2026-06-01", 4); err != nil {
		t.Fatal(err)
	}
}

func TestOneReviewPerEmployeePerDay(t *testing.T) {
	reset(t)
	employee, _ := newEmployee(t, "pessoa@empresa.example")
	admin := newAdmin(t, "admin@empresa.example")

	if err := insertReview(employee, admin, "2026-06-01", 4); err != nil {
		t.Fatal(err)
	}
	requireCode(t, insertReview(employee, admin, "2026-06-01", 5), "23505")
}

func TestUpdatedAtChangesOnUpdate(t *testing.T) {
	reset(t)
	ctx := context.Background()
	employee, _ := newEmployee(t, "pessoa@empresa.example")

	// Antecipa updated_at para provar que o gatilho grava a hora da alteração.
	if _, err := pool.Exec(ctx, `UPDATE employees SET updated_at = '2000-01-01' WHERE id = $1`,
		employee); err != nil {
		t.Fatal(err)
	}
	var updated time.Time
	err := pool.QueryRow(ctx, `UPDATE employees SET full_name = 'Outro nome' WHERE id = $1
		RETURNING updated_at`, employee).Scan(&updated)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Year() == 2000 {
		t.Fatal("updated_at não mudou na alteração")
	}
}

func TestSessionStoresOnlySHA256Hash(t *testing.T) {
	reset(t)
	_, user := newEmployee(t, "pessoa@empresa.example")

	_, err := pool.Exec(context.Background(), `INSERT INTO sessions (token_hash, user_id, expires_at)
		VALUES ('token-em-texto-puro'::bytea, $1, now() + interval '1 hour')`, user)
	requireCode(t, err, "23514")
}

// O usuário da API (ijs_app) só lê e grava dados: não altera a auditoria, não cria
// tabelas e não mexe no histórico de migrações. 42501 = permissão negada.
func TestAppRoleHasOnlyDataAccess(t *testing.T) {
	reset(t)
	ctx := context.Background()

	asApp := func(t *testing.T, sql string) error {
		t.Helper()
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if _, err := tx.Exec(ctx, "SET LOCAL ROLE ijs_app"); err != nil {
			t.Fatalf("usuário ijs_app indisponível (rode docker/postgres/02-create-app-role.sh): %v", err)
		}
		_, err = tx.Exec(ctx, sql)
		return err
	}

	allowed := []string{
		`INSERT INTO users (email) VALUES ('nova@empresa.example')`,
		`INSERT INTO audit_log (action) VALUES ('teste')`,
		`SELECT count(*) FROM employees`,
		`INSERT INTO departments (name) VALUES ('Nova área')`,
		`LOCK TABLE positions IN SHARE ROW EXCLUSIVE MODE`,
		`UPDATE performance_reviews SET review_date = review_date, score = 5, deliveries = '', strengths = '', improvements = ''`,
		`SELECT count(*) FROM active_promotions`,
	}
	for _, sql := range allowed {
		if err := asApp(t, sql); err != nil {
			t.Errorf("deveria permitir %q: %v", sql, err)
		}
	}

	denied := []string{
		`UPDATE audit_log SET action = 'alterada'`,
		`DELETE FROM audit_log`,
		`DELETE FROM performance_reviews`,
		`UPDATE performance_reviews SET reviewer_user_id = 1`,
		`UPDATE performance_reviews SET created_at = now()`,
		`TRUNCATE users CASCADE`,
		`CREATE TABLE invasora (id int)`,
		`DROP TABLE promotions`,
		`UPDATE promotions SET justification = 'alterada'`,
		`DELETE FROM promotions`,
		`TRUNCATE promotions CASCADE`,
		`UPDATE promotion_cancellations SET reason = 'alterado'`,
		`DELETE FROM promotion_cancellations`,
		`UPDATE active_promotions SET justification = 'alterada'`,
		`DELETE FROM active_promotions`,
		`SELECT * FROM goose_db_version`,
	}
	for _, sql := range denied {
		var pgErr *pgconn.PgError
		if err := asApp(t, sql); !errors.As(err, &pgErr) || pgErr.Code != "42501" {
			t.Errorf("deveria negar %q, recebi %v", sql, err)
		}
	}
}

// Lista fechada das permissões do ijs_app em cada tabela e view. O padrão do banco
// (02-create-app-role.sh) dá leitura e escrita a toda tabela nova: uma tabela de só
// inserção que esqueça o REVOKE na migração passaria sem aviso. Aqui ela faz o teste
// falhar até alguém decidir, nesta lista, o que a API pode fazer com ela.
// S = SELECT, I = INSERT, U = UPDATE, D = DELETE, T = TRUNCATE (nunca dado).
func TestAppRolePrivilegesAreDeclared(t *testing.T) {
	ctx := context.Background()
	expected := map[string]string{
		"active_promotions":       "S",
		"audit_log":               "S,I",
		"departments":             "S,I,U,D",
		"employees":               "S,I,U,D",
		"goose_db_version":        "",
		"login_attempts":          "S,I,U,D",
		"password_links":          "S,I,U,D",
		"performance_reviews":     "S,I", // UPDATE só nas colunas do texto e da nota
		"positions":               "S,I,U,D",
		"promotion_cancellations": "S,I",
		"promotions":              "S,I",
		"sessions":                "S,I,U,D",
		"teams":                   "S,I,U,D",
		"users":                   "S,I,U,D",
	}

	rows, err := pool.Query(ctx, `SELECT c.relname, concat_ws(',',
			CASE WHEN has_table_privilege('ijs_app', c.oid, 'SELECT') THEN 'S' END,
			CASE WHEN has_table_privilege('ijs_app', c.oid, 'INSERT') THEN 'I' END,
			CASE WHEN has_table_privilege('ijs_app', c.oid, 'UPDATE') THEN 'U' END,
			CASE WHEN has_table_privilege('ijs_app', c.oid, 'DELETE') THEN 'D' END,
			CASE WHEN has_table_privilege('ijs_app', c.oid, 'TRUNCATE') THEN 'T' END)
		FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public' AND c.relkind IN ('r', 'p', 'v', 'm')`)
	if err != nil {
		t.Fatalf("consultando permissões (o ijs_app existe? rode 02-create-app-role.sh): %v", err)
	}
	actual := map[string]string{}
	for rows.Next() {
		var name, privileges string
		if err := rows.Scan(&name, &privileges); err != nil {
			t.Fatal(err)
		}
		actual[name] = privileges
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	for name, got := range actual {
		want, declared := expected[name]
		switch {
		case !declared:
			t.Errorf("tabela nova %q: o ijs_app tem %q. Decida as permissões (REVOKE na migração) e declare-as aqui", name, got)
		case got != want:
			t.Errorf("%s: o ijs_app tem %q, esperado %q", name, got, want)
		}
	}
	for name := range expected {
		if _, ok := actual[name]; !ok {
			t.Errorf("%s está na lista mas não existe mais no banco: tire da lista", name)
		}
	}

	var columns string
	err = pool.QueryRow(ctx, `SELECT coalesce(string_agg(attname, ',' ORDER BY attname), '')
		FROM pg_attribute
		WHERE attrelid = 'performance_reviews'::regclass AND attnum > 0 AND NOT attisdropped
		  AND has_column_privilege('ijs_app', attrelid, attnum, 'UPDATE')`).Scan(&columns)
	if err != nil {
		t.Fatal(err)
	}
	if want := "deliveries,improvements,review_date,score,strengths"; columns != want {
		t.Errorf("performance_reviews: o ijs_app altera %q, esperado %q", columns, want)
	}
}

func TestPromotionMustChangePosition(t *testing.T) {
	reset(t)
	employee, _ := newEmployee(t, "pessoa@empresa.example")

	position := currentPosition(t, employee)
	_, err := pool.Exec(context.Background(), insertPromotion, employee, position, position, "2026-06-01", "x")
	requireConstraint(t, err, "promotion_changes_position")
}

func TestEmailIsLowercaseAndUnique(t *testing.T) {
	reset(t)
	ctx := context.Background()

	_, err := pool.Exec(ctx, `INSERT INTO users (email) VALUES ('Ana@Empresa.example')`)
	requireCode(t, err, "23514")

	if _, err := pool.Exec(ctx, `INSERT INTO users (email) VALUES ('ana@empresa.example')`); err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, `INSERT INTO users (email) VALUES ('ana@empresa.example')`)
	requireCode(t, err, "23505")
}

func TestSeedRunsTwiceWithoutDuplicates(t *testing.T) {
	reset(t)
	ctx := context.Background()
	for range 2 {
		if _, err := seed.Run(ctx, pool, today); err != nil {
			t.Fatal(err)
		}
	}

	var departments, teams, employees, reviewCount, promotions int64
	err := pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM departments), (SELECT count(*) FROM teams),
		(SELECT count(*) FROM employees), (SELECT count(*) FROM performance_reviews),
		(SELECT count(*) FROM promotions)`).
		Scan(&departments, &teams, &employees, &reviewCount, &promotions)
	if err != nil {
		t.Fatal(err)
	}
	if departments != 4 || teams != 10 || employees != 8 || reviewCount != 11 || promotions != 2 {
		t.Fatalf("contagens inesperadas: departamentos=%d times=%d pessoas=%d feedbacks=%d promoções=%d",
			departments, teams, employees, reviewCount, promotions)
	}
}

func TestSeedCreatesExpectedAlerts(t *testing.T) {
	reset(t)
	ctx := context.Background()
	if _, err := seed.Run(ctx, pool, today); err != nil {
		t.Fatal(err)
	}

	want := map[string]reviews.Status{
		"Bruno Costa":  reviews.StatusOverdue,
		"Carla Mendes": reviews.StatusOverdue,
		"Ana Ribeiro":  reviews.StatusDueSoon,
		"Diego Alves":  reviews.StatusDueSoon,
		"Igor Tavares": reviews.StatusOK,
	}
	for name, status := range want {
		var hired time.Time
		var lastReview *time.Time
		err := pool.QueryRow(ctx, `SELECT e.hire_date,
			(SELECT max(r.review_date) FROM performance_reviews r WHERE r.employee_id = e.id)
			FROM employees e WHERE e.full_name = $1`, name).Scan(&hired, &lastReview)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := reviews.AlertFor(hired, lastReview, today).Status; got != status {
			t.Errorf("%s: status %s, esperado %s", name, got, status)
		}
	}
}

func TestSeedReviewersFollowTeamLeader(t *testing.T) {
	reset(t)
	ctx := context.Background()
	if _, err := seed.Run(ctx, pool, today); err != nil {
		t.Fatal(err)
	}

	// Líder avalia o próprio time; quem lidera, ou está em time sem líder, é avaliado pelo admin.
	want := map[string]string{
		"Ana Ribeiro":  "helena@empresa.example",
		"Bruno Costa":  "igor@empresa.example",
		"Helena Prado": "admin@empresa.example",
		"Igor Tavares": "admin@empresa.example",
		"Carla Mendes": "admin@empresa.example",
	}
	for name, reviewer := range want {
		var got string
		err := pool.QueryRow(ctx, `SELECT u.email FROM performance_reviews r
			JOIN employees e ON e.id = r.employee_id
			JOIN users u ON u.id = r.reviewer_user_id
			WHERE e.full_name = $1`, name).Scan(&got)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got != reviewer {
			t.Errorf("%s avaliado por %s, esperado %s", name, got, reviewer)
		}
	}
}

func TestSeedUsersCannotLogIn(t *testing.T) {
	reset(t)
	ctx := context.Background()
	if _, err := seed.Run(ctx, pool, today); err != nil {
		t.Fatal(err)
	}

	var withPassword int64
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE password_hash IS NOT NULL`).
		Scan(&withPassword); err != nil {
		t.Fatal(err)
	}
	if withPassword != 0 {
		t.Fatalf("%d usuários de exemplo têm senha", withPassword)
	}
}
