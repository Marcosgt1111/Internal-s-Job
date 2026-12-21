package reviews

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"internaljobsite/internal/accounts"
	"internaljobsite/internal/platform/httpapi"
	"internaljobsite/internal/store"
)

func TestCheckReviewer(t *testing.T) {
	const person, leader = 10, 20
	tests := []struct {
		name    string
		viewer  accounts.Viewer
		subject Subject
		want    error
	}{
		{"líder do time", accounts.Viewer{EmployeeID: leader}, Subject{LeaderID: leader, IsActive: true}, nil},
		{"admin que lidera o time", accounts.Viewer{IsAdmin: true, EmployeeID: leader}, Subject{LeaderID: leader, IsActive: true}, nil},
		{"admin, sem líder", accounts.Viewer{IsAdmin: true}, Subject{IsActive: true}, nil},
		{"admin, quem lidera o próprio time", accounts.Viewer{IsAdmin: true}, Subject{LeaderID: person, IsActive: true}, nil},
		{"admin, com líder", accounts.Viewer{IsAdmin: true}, Subject{LeaderID: leader, IsActive: true}, ErrHasLeader},
		{"outro líder", accounts.Viewer{EmployeeID: 30}, Subject{LeaderID: leader, IsActive: true}, ErrHasLeader},
		{"quem não lidera, sem líder", accounts.Viewer{EmployeeID: 30}, Subject{IsActive: true}, ErrHasLeader},
		{"a si mesmo", accounts.Viewer{IsAdmin: true, EmployeeID: person}, Subject{IsActive: true}, ErrSelfReview},
		{"líder a si mesmo", accounts.Viewer{EmployeeID: person}, Subject{LeaderID: person, IsActive: true}, ErrSelfReview},
		{"conta desativada", accounts.Viewer{IsAdmin: true}, Subject{}, ErrInactive},
		{"sem identificação", accounts.Viewer{}, Subject{IsActive: true}, ErrHasLeader},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.subject.EmployeeID = person
			if got := CheckReviewer(tt.viewer, tt.subject); !errors.Is(got, tt.want) {
				t.Errorf("recebi %v, esperado %v", got, tt.want)
			}
		})
	}
}

func parseDate(t *testing.T, text string) time.Time {
	t.Helper()
	date, err := time.Parse(time.DateOnly, text)
	if err != nil {
		t.Fatal(err)
	}
	return date
}

func windowText(w *Window) string {
	if w == nil {
		return ""
	}
	return time.Time(w.MinDate).Format(time.DateOnly) + " " + time.Time(w.MaxDate).Format(time.DateOnly)
}

func TestNewReviewWindow(t *testing.T) {
	for _, tt := range []struct{ name, hired, last, want string }{
		{"um ciclo para trás", "2020-01-01", "", "2026-06-13 2026-12-13"},
		{"admissão recente", "2026-10-05", "", "2026-10-05 2026-12-13"},
		{"depois do último feedback", "2020-01-01", "2026-12-10", "2026-12-11 2026-12-13"},
		{"feedback no começo do período", "2020-01-01", "2026-06-13", "2026-06-14 2026-12-13"},
		{"último feedback antigo", "2020-01-01", "2025-01-01", "2026-06-13 2026-12-13"},
		{"já avaliada hoje", "2020-01-01", "2026-12-13", ""},
		{"admissão futura", "2027-01-04", "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			subject := Subject{EmployeeID: 1, IsActive: true, HireDate: parseDate(t, tt.hired)}
			if tt.last != "" {
				last := parseDate(t, tt.last)
				subject.LastReview = &last
			}
			got := windowText(NewReviewWindow(accounts.Viewer{IsAdmin: true}, subject, parseDate(t, "2026-12-13")))
			if got != tt.want {
				t.Errorf("recebi %q, esperado %q", got, tt.want)
			}
		})
	}
}

func TestEditWindow(t *testing.T) {
	saoPaulo, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	// 23h30 do dia 12 em São Paulo já é dia 13 em UTC.
	created := time.Date(2026, 12, 12, 23, 30, 0, 0, saoPaulo)
	author := accounts.Viewer{UserID: 7, IsAdmin: true}
	subject := Subject{EmployeeID: 1, IsActive: true, HireDate: parseDate(t, "2020-01-01")}
	withLeader := subject
	withLeader.LeaderID = 99
	row := func(date string) store.ListEmployeeReviewsRow {
		return store.ListEmployeeReviewsRow{
			ReviewerUserID: author.UserID, CreatedAt: pgtype.Timestamptz{Time: created.UTC(), Valid: true},
			ReviewDate: pgDate(parseDate(t, date)),
		}
	}
	rows := []store.ListEmployeeReviewsRow{row("2026-12-12"), row("2026-09-01")}

	for _, tt := range []struct {
		name    string
		viewer  accounts.Viewer
		subject Subject
		rows    []store.ListEmployeeReviewsRow
		after   time.Duration
		want    string
	}{
		{"no dia seguinte, até o dia do registro", author, subject, rows, 23 * time.Hour, "2026-09-02 2026-12-12"},
		{"depois de 24 horas", author, subject, rows, 24 * time.Hour, ""},
		{"outra pessoa", accounts.Viewer{UserID: 8, IsAdmin: true}, subject, rows, time.Hour, ""},
		{"a pessoa ganhou um líder", author, withLeader, rows, time.Hour, ""},
		{"sem feedback", author, subject, nil, time.Hour, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := windowText(EditWindow(tt.viewer, tt.subject, tt.rows, created.Add(tt.after))); got != tt.want {
				t.Errorf("recebi %q, esperado %q", got, tt.want)
			}
		})
	}
}

func TestParseTexts(t *testing.T) {
	body := reviewRequest{
		Date: "2026-12-12", Score: 4, Strengths: strings.Repeat("ã", maxTextRunes),
		Deliveries: "  Migrou a API\r\nSem incidentes\x00\v\tOk  ",
	}
	data, err := parse(body)
	if err != nil {
		t.Fatal(err)
	}
	if data.deliveries != "Migrou a API\nSem incidentes\n\tOk" {
		t.Errorf("texto: %q", data.deliveries)
	}
	body.Strengths += "a"
	if _, err := parse(body); err == nil {
		t.Error("aceitou texto acima do limite")
	}
}

func TestParseRefusesInvisibleText(t *testing.T) {
	invisible := "\u200b \u200b"
	_, err := parse(reviewRequest{Date: "2026-12-01", Score: 4, Deliveries: invisible})
	var field *httpapi.FieldError
	if !errors.As(err, &field) || field.Code != "invalid_deliveries" {
		t.Errorf("entregas só com caracteres invisíveis: %v", err)
	}
	data, err := parse(reviewRequest{Date: "2026-12-01", Score: 4, Deliveries: "Entregou", Strengths: invisible})
	if err != nil || data.strengths != "" {
		t.Errorf("campo opcional invisível: %q, %v", data.strengths, err)
	}
	if _, err := parse(reviewRequest{Date: "2026-02-30", Score: 4, Deliveries: "Entregou"}); !errors.As(err, &field) ||
		field.Message != "Data inválida. Confira o dia, o mês e o ano." {
		t.Errorf("data inexistente: %v", err)
	}
}
