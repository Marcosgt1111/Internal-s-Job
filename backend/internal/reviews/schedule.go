// Package reviews contém as regras do ciclo de feedback: um feedback a cada
// 6 meses, com alerta 30 dias antes do prazo.
package reviews

import "time"

const (
	IntervalMonths  = 6
	AlertWindowDays = 30
)

type Status string

const (
	StatusOK      Status = "ok"
	StatusDueSoon Status = "due_soon"
	StatusOverdue Status = "overdue"
)

type Alert struct {
	DueDate      time.Time
	Status       Status
	DaysUntilDue int
}

// DateOf descarta o horário e devolve a data do calendário à meia-noite em UTC.
func DateOf(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// AddMonths soma meses e usa o último dia do mês quando o dia não existe
// (31/08 + 6 meses = 28/02). O time.AddDate do Go normalizaria para 03/03.
func AddMonths(date time.Time, months int) time.Time {
	year, month, day := date.Date()
	index := int(month) - 1 + months
	year += index / 12
	index %= 12
	if index < 0 {
		index += 12
		year--
	}
	target := time.Month(index + 1)
	if last := daysIn(year, target); day > last {
		day = last
	}
	return time.Date(year, target, day, 0, 0, 0, 0, time.UTC)
}

// NextReviewDate conta a partir do último feedback ou, se não houver, da admissão.
func NextReviewDate(hireDate time.Time, lastReview *time.Time) time.Time {
	start := hireDate
	if lastReview != nil {
		start = *lastReview
	}
	return AddMonths(start, IntervalMonths)
}

func StatusFor(dueDate, today time.Time) Status {
	days := daysBetween(today, dueDate)
	switch {
	case days < 0:
		return StatusOverdue
	case days <= AlertWindowDays:
		return StatusDueSoon
	default:
		return StatusOK
	}
}

func AlertFor(hireDate time.Time, lastReview *time.Time, today time.Time) Alert {
	due := NextReviewDate(hireDate, lastReview)
	return Alert{DueDate: due, Status: StatusFor(due, today), DaysUntilDue: daysBetween(today, due)}
}

func daysIn(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func daysBetween(from, to time.Time) int {
	return int(DateOf(to).Sub(DateOf(from)).Hours() / 24)
}
