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
		employees, performance_reviews, promotions RESTART IDENTITY CASCADE`)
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

func newEmployee(t *testing.T, email string) int64 {
	t.Helper()
	ctx := context.Background()

	var positionID, userID, employeeID int64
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
	return employeeID
}

func TestReviewScoreMustBeBetween1And5(t *testing.T) {
	reset(t)
	employee := newEmployee(t, "pessoa@empresa.example")
	reviewer := newEmployee(t, "lider@empresa.example")

	_, err := pool.Exec(context.Background(), `INSERT INTO performance_reviews
		(employee_id, reviewer_id, review_date, score, deliveries)
		VALUES ($1, $2, '2026-06-01', 6, 'x')`, employee, reviewer)
	requireCode(t, err, "23514")
}

func TestPromotionMustChangePosition(t *testing.T) {
	reset(t)
	employee := newEmployee(t, "pessoa@empresa.example")

	_, err := pool.Exec(context.Background(), `INSERT INTO promotions
		(employee_id, old_position_id, new_position_id, effective_date)
		SELECT id, position_id, position_id, '2026-06-01' FROM employees WHERE id = $1`, employee)
	requireCode(t, err, "23514")
}

func TestEmployeeCannotManageThemselves(t *testing.T) {
	reset(t)
	employee := newEmployee(t, "pessoa@empresa.example")

	_, err := pool.Exec(context.Background(),
		`UPDATE employees SET manager_id = id WHERE id = $1`, employee)
	requireCode(t, err, "23514")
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
	if departments != 4 || teams != 10 || employees != 8 || reviewCount != 7 || promotions != 1 {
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
