package dashboard

import (
	"testing"
	"time"

	"internaljobsite/internal/store"
)

func TestIsReady(t *testing.T) {
	today := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	yearAgo := today.AddDate(-1, 0, 0)
	for _, tt := range []struct {
		name    string
		since   time.Time
		count   int64
		average float64
		want    bool
	}{
		{"no limite", yearAgo, 2, 4.5, true},
		{"acima do limite", yearAgo.AddDate(-2, 0, 0), 5, 5, true},
		{"falta um dia no nível", yearAgo.AddDate(0, 0, 1), 2, 5, false},
		{"um feedback só", yearAgo, 1, 5, false},
		{"média que só chega a 4,5 arredondada", yearAgo, 9, 4.46, false},
		{"sem feedback", yearAgo, 0, 0, false},
	} {
		if got := isReady(tt.since, tt.count, tt.average, today); got != tt.want {
			t.Errorf("%s: %v", tt.name, got)
		}
	}
}

func TestNextLevel(t *testing.T) {
	level, steps := store.PositionLevelJunior, 0
	for {
		next, ok := nextLevel(level)
		if !ok {
			break
		}
		level, steps = next, steps+1
	}
	if level != store.PositionLevelSpecialist || steps != 3 {
		t.Errorf("parou em %s depois de %d níveis", level, steps)
	}
}
