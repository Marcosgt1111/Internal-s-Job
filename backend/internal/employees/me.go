package employees

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"internaljobsite/internal/platform/httpapi"
	"internaljobsite/internal/reviews"
	"internaljobsite/internal/store"
)

// ownSpace é o que cada pessoa vê de si mesma em Meu espaço.
type ownSpace struct {
	Name            string               `json:"name"`
	Title           string               `json:"title"`
	Level           store.PositionLevel  `json:"level"`
	Team            *string              `json:"team"`
	Leader          *string              `json:"leader"` // nil: quem conversa é a administração
	HireDate        httpapi.Date         `json:"hireDate"`
	BaseSalaryCents int64                `json:"baseSalaryCents"`
	NextFeedback    reviews.NextFeedback `json:"nextFeedback"`
	Reviews         []review             `json:"reviews"`
	PendingReviews  []pendingReview      `json:"pendingReviews"`
	Career          []careerStep         `json:"career"`
}

// me devolve o cadastro de quem está logado. employeeID vem da sessão, nunca da requisição.
func (s *Service) me(ctx context.Context, employeeID int64) (ownSpace, error) {
	if employeeID == 0 {
		return ownSpace{}, ErrNoRecord
	}
	row, err := s.queries.GetOwnEmployee(ctx, employeeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ownSpace{}, ErrNoRecord
	}
	if err != nil {
		return ownSpace{}, fmt.Errorf("buscar o próprio cadastro: %w", err)
	}
	reviewRows, err := s.queries.ListEmployeeReviews(ctx, employeeID)
	if err != nil {
		return ownSpace{}, fmt.Errorf("listar feedbacks: %w", err)
	}
	promotions, err := s.queries.ListEmployeePromotions(ctx, employeeID)
	if err != nil {
		return ownSpace{}, fmt.Errorf("listar promoções: %w", err)
	}
	salary, err := s.queries.GetEmployeeSalary(ctx, employeeID)
	if err != nil {
		return ownSpace{}, fmt.Errorf("buscar salário: %w", err)
	}

	now := time.Now().In(s.location)
	visible, pending := reviews.SplitVisible(reviewRows, now)
	result := ownSpace{
		Name: row.FullName, Title: row.Title, Level: row.Level, Team: textOrNil(row.TeamName),
		HireDate: httpapi.Date(row.HireDate.Time), BaseSalaryCents: salary,
		// O prazo conta também a conversa ainda não liberada: a data não revela o conteúdo.
		NextFeedback: reviews.NextFeedbackFor(row.HireDate.Time, reviews.LastDate(reviewRows), reviews.DateOf(now)),
		Reviews:      reviewsOf(visible), PendingReviews: pendingOf(pending, s.location),
		Career: withoutJustification(careerOf(row.Title, row.Level, row.HireDate.Time, promotions)),
	}
	if row.LeaderID.Int64 != row.ID {
		result.Leader = textOrNil(row.LeaderName)
	}
	return result, nil
}

// withoutJustification prepara a trajetória para a própria pessoa: a justificativa foi escrita para
// a gestão.
func withoutJustification(career []careerStep) []careerStep {
	for i := range career {
		career[i].Justification = nil
	}
	return career
}
