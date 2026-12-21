package maintenance

import (
	"testing"
	"time"
)

func TestNextRunIsTheNextThreeOClock(t *testing.T) {
	saoPaulo := time.FixedZone("BRT", -3*60*60)
	for now, want := range map[time.Time]time.Time{
		time.Date(2026, 12, 20, 1, 0, 0, 0, saoPaulo):  time.Date(2026, 12, 20, 3, 0, 0, 0, saoPaulo),
		time.Date(2026, 12, 20, 3, 0, 0, 0, saoPaulo):  time.Date(2026, 12, 21, 3, 0, 0, 0, saoPaulo),
		time.Date(2026, 12, 31, 22, 0, 0, 0, saoPaulo): time.Date(2027, 1, 1, 3, 0, 0, 0, saoPaulo),
	} {
		if got := NextRun(now); !got.Equal(want) {
			t.Errorf("NextRun(%v) = %v, esperava %v", now, got, want)
		}
	}
}
