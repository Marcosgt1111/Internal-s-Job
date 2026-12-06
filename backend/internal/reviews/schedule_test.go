package reviews

import (
	"testing"
	"time"
)

func date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func TestAddMonths(t *testing.T) {
	cases := []struct {
		start  time.Time
		months int
		want   time.Time
	}{
		{date(2026, 1, 15), 6, date(2026, 7, 15)},
		{date(2026, 8, 31), 6, date(2027, 2, 28)},
		{date(2027, 8, 31), 6, date(2028, 2, 29)},
		{date(2026, 11, 10), 6, date(2027, 5, 10)},
		{date(2026, 3, 15), -6, date(2025, 9, 15)},
		{date(2026, 1, 31), -1, date(2025, 12, 31)},
		{date(2026, 3, 31), -13, date(2025, 2, 28)},
	}
	for _, tc := range cases {
		if got := AddMonths(tc.start, tc.months); !got.Equal(tc.want) {
			t.Errorf("AddMonths(%s, %d) = %s, esperado %s",
				tc.start.Format(time.DateOnly), tc.months, got.Format(time.DateOnly),
				tc.want.Format(time.DateOnly))
		}
	}
}

func TestNextReviewDate(t *testing.T) {
	if got := NextReviewDate(date(2026, 1, 10), nil); !got.Equal(date(2026, 7, 10)) {
		t.Errorf("primeiro feedback conta da admissão: %s", got.Format(time.DateOnly))
	}
	last := date(2026, 2, 1)
	if got := NextReviewDate(date(2020, 1, 10), &last); !got.Equal(date(2026, 8, 1)) {
		t.Errorf("feedbacks seguintes contam do último: %s", got.Format(time.DateOnly))
	}
}

func TestStatusForBoundaries(t *testing.T) {
	today := date(2026, 11, 7)
	cases := []struct {
		due  time.Time
		want Status
	}{
		{date(2026, 11, 6), StatusOverdue},
		{date(2026, 11, 7), StatusDueSoon},
		{date(2026, 12, 7), StatusDueSoon},
		{date(2026, 12, 8), StatusOK},
	}
	for _, tc := range cases {
		if got := StatusFor(tc.due, today); got != tc.want {
			t.Errorf("StatusFor(%s) = %s, esperado %s", tc.due.Format(time.DateOnly), got, tc.want)
		}
	}
}

func TestAlertFor(t *testing.T) {
	last := date(2026, 6, 1)
	alert := AlertFor(date(2026, 1, 10), &last, date(2026, 11, 7))
	if !alert.DueDate.Equal(date(2026, 12, 1)) || alert.Status != StatusDueSoon || alert.DaysUntilDue != 24 {
		t.Fatalf("alerta inesperado: %+v", alert)
	}
}

func TestDateOfIgnoresTimeOfDay(t *testing.T) {
	saoPaulo := time.FixedZone("BRT", -3*60*60)
	got := DateOf(time.Date(2026, 11, 17, 23, 30, 0, 0, saoPaulo))
	if !got.Equal(date(2026, 11, 17)) {
		t.Fatalf("DateOf = %s", got)
	}
}
