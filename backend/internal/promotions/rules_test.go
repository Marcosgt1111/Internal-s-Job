package promotions

import (
	"slices"
	"testing"
	"time"

	"internaljobsite/internal/store"
)

func day(year int, month time.Month, d int) time.Time {
	return time.Date(year, month, d, 0, 0, 0, 0, time.UTC)
}

func TestMissing(t *testing.T) {
	today := day(2026, 12, 18)
	yearAgo := today.AddDate(-1, 0, 0)
	pleno := store.PositionLevelPleno
	for _, tt := range []struct {
		name    string
		level   store.PositionLevel
		since   time.Time
		count   int64
		average float64
		want    []string
	}{
		{"no limite", pleno, yearAgo, 2, 4.5, nil},
		{"acima do limite", pleno, yearAgo.AddDate(-2, 0, 0), 5, 5, nil},
		{"falta um dia no nível", pleno, yearAgo.AddDate(0, 0, 1), 2, 5, []string{"months"}},
		{"um feedback só", pleno, yearAgo, 1, 5, []string{"reviews"}},
		{"média que só chega a 4,5 arredondada", pleno, yearAgo, 9, 4.46, []string{"average"}},
		{"sem feedback", pleno, yearAgo, 0, 0, []string{"average", "reviews"}},
		{"especialista", store.PositionLevelSpecialist, yearAgo, 2, 5, []string{"last_level"}},
	} {
		got := Missing(tt.level, tt.since, tt.count, tt.average, today)
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: %v, esperava %v", tt.name, got, tt.want)
		}
	}
}

func TestNextLevel(t *testing.T) {
	level, steps := store.PositionLevelJunior, 0
	for {
		next, ok := NextLevel(level)
		if !ok {
			break
		}
		level, steps = next, steps+1
	}
	if level != store.PositionLevelSpecialist || steps != 3 {
		t.Errorf("parou em %s depois de %d níveis", level, steps)
	}
}

func TestKindOf(t *testing.T) {
	current := positionFacts{id: 1, level: store.PositionLevelPleno, salaryCents: 900000}
	for _, tt := range []struct {
		name     string
		proposed positionFacts
		want     Kind
		ok       bool
	}{
		{"próximo nível", positionFacts{2, store.PositionLevelSenior, 1500000}, KindNext, true},
		{"pula um nível", positionFacts{3, store.PositionLevelSpecialist, 2000000}, KindSkip, true},
		{"outro cargo no mesmo nível", positionFacts{4, store.PositionLevelPleno, 900000}, KindLateral, true},
		{"o mesmo cargo", positionFacts{1, store.PositionLevelPleno, 900000}, "", false},
		{"desce de nível", positionFacts{5, store.PositionLevelJunior, 1000000}, "", false},
		{"reduz a remuneração", positionFacts{6, store.PositionLevelSenior, 899999}, "", false},
	} {
		got, ok := kindOf(current, tt.proposed)
		if got != tt.want || ok != tt.ok {
			t.Errorf("%s: %q %v", tt.name, got, ok)
		}
	}
}

func TestDateWindow(t *testing.T) {
	today := day(2026, 12, 20)
	for _, tt := range []struct {
		name      string
		hire      time.Time
		last      *time.Time
		min, max  string
		available bool
	}{
		{"até 30 dias atrás", day(2020, 1, 1), nil, "2026-11-20", "2026-12-20", true},
		{"depois da admissão", day(2026, 12, 10), nil, "2026-12-11", "2026-12-20", true},
		{"depois da última promoção", day(2020, 1, 1), ptr(day(2026, 12, 1)), "2026-12-02", "2026-12-20", true},
		{"promovida hoje", day(2020, 1, 1), ptr(today), "", "", false},
		{"admitida hoje", today, nil, "", "", false},
		{"admissão futura", day(2027, 2, 1), nil, "", "", false},
	} {
		window := dateWindow(tt.hire, tt.last, today)
		if (window != nil) != tt.available {
			t.Errorf("%s: janela %v", tt.name, window)
			continue
		}
		if window == nil {
			continue
		}
		minDate, maxDate := time.Time(window.MinDate).Format(time.DateOnly), time.Time(window.MaxDate).Format(time.DateOnly)
		if minDate != tt.min || maxDate != tt.max {
			t.Errorf("%s: de %s a %s", tt.name, minDate, maxDate)
		}
	}
}

func TestTrend(t *testing.T) {
	for _, tt := range []struct {
		name   string
		scores []int16
		want   string
	}{
		{"sem feedback", nil, "none"},
		{"um feedback", []int16{5}, "few"},
		{"subindo", []int16{5, 4}, "up"},
		{"caindo", []int16{3, 4, 4}, "down"},
		{"estável", []int16{4, 4, 5, 4}, "stable"},
		// Só os 5 mais recentes: a nota 1, a sexta, não entra.
		{"só os cinco mais recentes", []int16{5, 5, 5, 5, 5, 1}, "stable"},
	} {
		if got := trendOf(tt.scores); got.Kind != tt.want {
			t.Errorf("%s: %s", tt.name, got.Kind)
		}
	}
}

func TestLateGaps(t *testing.T) {
	dates := []time.Time{day(2026, 12, 1), day(2026, 6, 1), day(2025, 11, 1), day(2025, 5, 1)}
	// 01/06 → 01/12 está no prazo; 01/11 → 01/06 passou; 01/05 → 01/11 está no prazo.
	if got := lateGaps(dates); got != 1 {
		t.Errorf("atrasos: %d", got)
	}
	if got := lateGaps(dates[:1]); got != 0 {
		t.Errorf("um feedback só: %d", got)
	}
}

func TestCancelUntil(t *testing.T) {
	registered := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	if CancelUntil(registered, registered.Add(cancelPeriod-time.Second)) == nil {
		t.Error("ainda deveria poder anular")
	}
	if CancelUntil(registered, registered.Add(cancelPeriod)) != nil {
		t.Error("o prazo já passou")
	}
}

func ptr(t time.Time) *time.Time { return &t }
