package reviews

import (
	"errors"
	"time"

	"internaljobsite/internal/accounts"
	"internaljobsite/internal/platform/httpapi"
	"internaljobsite/internal/store"
)

// editPeriod é o tempo que quem registrou tem para corrigir o próprio feedback.
const editPeriod = 24 * time.Hour

var (
	ErrSelfReview = errors.New("ninguém avalia a si mesmo")
	ErrInactive   = errors.New("a conta da pessoa está desativada")
	ErrHasLeader  = errors.New("a pessoa é avaliada pelo líder do time")
	ErrLocked     = errors.New("o feedback não pode mais ser corrigido")
)

// Subject é a pessoa avaliada, com o que as regras precisam saber dela.
type Subject struct {
	EmployeeID int64
	IsActive   bool
	LeaderID   int64 // zero: sem time ou time sem líder
	HireDate   time.Time
	LastReview *time.Time // nil: ainda sem feedback
}

// Window são as datas aceitas para a conversa, do primeiro ao último dia.
type Window struct {
	MinDate httpapi.Date `json:"minDate"`
	MaxDate httpapi.Date `json:"maxDate"`
}

func (w Window) contains(date time.Time) bool {
	return !date.Before(time.Time(w.MinDate)) && !date.After(time.Time(w.MaxDate))
}

// NextFeedback é o prazo do próximo feedback, como vai nas respostas da API.
type NextFeedback struct {
	DueDate      httpapi.Date `json:"dueDate"`
	Status       Status       `json:"status"`
	DaysUntilDue int          `json:"daysUntilDue"`
}

func NextFeedbackFor(hireDate time.Time, lastReview *time.Time, today time.Time) NextFeedback {
	alert := AlertFor(hireDate, lastReview, today)
	return NextFeedback{
		DueDate: httpapi.Date(alert.DueDate), Status: alert.Status, DaysUntilDue: alert.DaysUntilDue,
	}
}

// CheckReviewer diz se viewer é quem avalia a pessoa: o líder do time ou, para quem não tem
// líder acima, um administrador. Quem viewer nem enxerga já ficou de fora na consulta ao banco.
func CheckReviewer(viewer accounts.Viewer, subject Subject) error {
	switch {
	case subject.EmployeeID == viewer.EmployeeID:
		return ErrSelfReview
	case !subject.IsActive:
		return ErrInactive
	case subject.LeaderID != 0 && subject.LeaderID == viewer.EmployeeID:
		return nil
	case viewer.IsAdmin && (subject.LeaderID == 0 || subject.LeaderID == subject.EmployeeID):
		return nil
	default:
		return ErrHasLeader
	}
}

// NewReviewWindow devolve as datas que viewer pode usar num feedback novo, ou nil se não
// puder avaliar a pessoa agora.
func NewReviewWindow(viewer accounts.Viewer, subject Subject, today time.Time) *Window {
	if CheckReviewer(viewer, subject) != nil {
		return nil
	}
	return windowFor(subject.HireDate, subject.LastReview, today)
}

// EditWindow devolve as datas que viewer pode usar ao corrigir o último feedback, ou nil se não
// puder corrigir. rows vem do mais recente para o mais antigo. O limite é o dia do registro:
// uma conversa aceita ontem continua aceita hoje.
func EditWindow(
	viewer accounts.Viewer, subject Subject, rows []store.ListEmployeeReviewsRow, now time.Time,
) *Window {
	if len(rows) == 0 || rows[0].ReviewerUserID != viewer.UserID ||
		now.Sub(rows[0].CreatedAt.Time) >= editPeriod || CheckReviewer(viewer, subject) != nil {
		return nil
	}
	created := DateOf(rows[0].CreatedAt.Time.In(now.Location()))
	return windowFor(subject.HireDate, LastDate(rows[1:]), created)
}

// VisibleFrom diz quando a pessoa avaliada passa a ver o feedback: só depois do prazo de correção,
// para nunca ler um texto que ainda pode mudar.
func VisibleFrom(createdAt time.Time) time.Time {
	return createdAt.Add(editPeriod)
}

// VisibleUntil é o registro mais recente que a pessoa avaliada já pode ver agora.
func VisibleUntil(now time.Time) time.Time {
	return now.Add(-editPeriod)
}

// SplitVisible separa os feedbacks que a própria pessoa já pode ver dos que ainda esperam o prazo
// de correção. A ordem de rows é mantida.
func SplitVisible(
	rows []store.ListEmployeeReviewsRow, now time.Time,
) (visible, pending []store.ListEmployeeReviewsRow) {
	for _, row := range rows {
		if now.Before(VisibleFrom(row.CreatedAt.Time)) {
			pending = append(pending, row)
		} else {
			visible = append(visible, row)
		}
	}
	return visible, pending
}

// LastDate devolve a data do primeiro item de rows, que vem do mais recente para o mais antigo.
func LastDate(rows []store.ListEmployeeReviewsRow) *time.Time {
	if len(rows) == 0 {
		return nil
	}
	return &rows[0].ReviewDate.Time
}

// windowFor aceita conversas até today, depois da admissão e do feedback anterior. Antes de um
// ciclo inteiro atrás não: o próximo prazo já nasceria vencido.
func windowFor(hireDate time.Time, previous *time.Time, today time.Time) *Window {
	first := AddMonths(today, -IntervalMonths)
	if hireDate.After(first) {
		first = hireDate
	}
	if previous != nil && !previous.Before(first) {
		first = previous.AddDate(0, 0, 1)
	}
	if first.After(today) {
		return nil
	}
	return &Window{MinDate: httpapi.Date(first), MaxDate: httpapi.Date(today)}
}
