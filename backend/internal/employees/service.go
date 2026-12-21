package employees

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"internaljobsite/internal/accounts"
	"internaljobsite/internal/platform/httpapi"
	"internaljobsite/internal/promotions"
	"internaljobsite/internal/reviews"
	"internaljobsite/internal/store"
)

type Service struct {
	pool     *pgxpool.Pool
	queries  *store.Queries
	location *time.Location
}

func NewService(pool *pgxpool.Pool, location *time.Location) *Service {
	return &Service{pool: pool, queries: store.New(pool), location: location}
}

// list devolve as pessoas que viewer pode ver, com o prazo mais urgente primeiro.
func (s *Service) list(ctx context.Context, viewer accounts.Viewer) ([]employeeSummary, error) {
	now := time.Now()
	rows, err := s.queries.ListEmployees(ctx, store.ListEmployeesParams{
		IsAdmin: viewer.IsAdmin, ViewerEmployeeID: viewer.EmployeeID,
		OwnVisibleUntil: pgtype.Timestamptz{Time: reviews.VisibleUntil(now), Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("listar colaboradores: %w", err)
	}
	today := reviews.DateOf(now.In(s.location))
	list := make([]employeeSummary, len(rows))
	for i, row := range rows {
		subject := reviews.Subject{
			EmployeeID: row.ID, IsActive: row.IsActive, LeaderID: row.LeaderID.Int64,
			HireDate: row.HireDate.Time, LastReview: dateOrNil(row.LastReviewDate),
		}
		list[i] = employeeSummary{
			ID: row.ID, Name: row.FullName, Title: row.Title, Level: row.Level, Team: textOrNil(row.TeamName),
			StudyArea: row.StudyArea, HireDate: httpapi.Date(row.HireDate.Time), IsActive: row.IsActive,
			CanReview:    reviews.NewReviewWindow(viewer, subject, today) != nil,
			NextFeedback: reviews.NextFeedbackFor(subject.HireDate, subject.LastReview, today),
		}
		if row.HasAverage {
			average := math.Round(row.AverageScore*10) / 10
			list[i].AverageScore = &average
		}
	}
	// A consulta já vem em ordem de nome, que decide os empates.
	slices.SortStableFunc(list, func(a, b employeeSummary) int {
		return cmp.Compare(a.NextFeedback.DaysUntilDue, b.NextFeedback.DaysUntilDue)
	})
	return list, nil
}

// profile devolve uma pessoa que viewer pode ver. Salário e dados da conta só vão para
// administradores.
func (s *Service) profile(ctx context.Context, viewer accounts.Viewer, id int64) (profile, error) {
	row, err := s.queries.GetEmployee(ctx, store.GetEmployeeParams{
		ID: id, IsAdmin: viewer.IsAdmin, ViewerEmployeeID: viewer.EmployeeID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return profile{}, ErrNotFound
	}
	if err != nil {
		return profile{}, fmt.Errorf("buscar colaborador: %w", err)
	}
	reviewRows, err := s.queries.ListEmployeeReviews(ctx, id)
	if err != nil {
		return profile{}, fmt.Errorf("listar feedbacks: %w", err)
	}
	history, err := s.queries.ListEmployeePromotions(ctx, id)
	if err != nil {
		return profile{}, fmt.Errorf("listar promoções: %w", err)
	}

	now := time.Now().In(s.location)
	// Quem abre o próprio perfil segue a regra de Meu espaço.
	visible, pending := reviewRows, []store.ListEmployeeReviewsRow(nil)
	career := careerOf(row.Title, row.Level, row.HireDate.Time, history)
	if row.ID == viewer.EmployeeID {
		visible, pending = reviews.SplitVisible(reviewRows, now)
		career = withoutJustification(career)
	}
	result := profile{
		ID: row.ID, Name: row.FullName, Title: row.Title, Level: row.Level, Team: textOrNil(row.TeamName),
		Department: textOrNil(row.DepartmentName), HireDate: httpapi.Date(row.HireDate.Time),
		StudyArea: row.StudyArea, Specialization: row.Specialization, IsActive: row.IsActive,
		Reviews: reviewsOf(visible), PendingReviews: pendingOf(pending, s.location),
		Career: career,
	}
	if row.LeaderID.Int64 != row.ID {
		result.Leader = textOrNil(row.LeaderName)
	}
	subject := reviews.Subject{
		EmployeeID: row.ID, IsActive: row.IsActive, LeaderID: row.LeaderID.Int64,
		HireDate: row.HireDate.Time, LastReview: reviews.LastDate(reviewRows),
	}
	result.NewReviewWindow = reviews.NewReviewWindow(viewer, subject, reviews.DateOf(now))
	result.NextFeedback = reviews.NextFeedbackFor(subject.HireDate, subject.LastReview, reviews.DateOf(now))
	if len(result.Reviews) > 0 {
		// Só o último feedback pode ser corrigido, e ninguém corrige o próprio.
		result.Reviews[0].EditWindow = reviews.EditWindow(viewer, subject, reviewRows, now)
	}

	if viewer.IsAdmin {
		hasHistory := len(reviewRows) > 0 || len(history) > 0
		if result.Admin, err = s.adminProfile(ctx, row, hasHistory); err != nil {
			return profile{}, err
		}
		isSelf := row.ID == viewer.EmployeeID
		result.Admin.CanPromote = row.IsActive && !isSelf
		if len(history) > 0 {
			records, err := promotions.Records(ctx, s.queries, row.ID, history[0].ID, isSelf, now)
			if err != nil {
				return profile{}, err
			}
			for i := range result.Career {
				if record, ok := records[result.Career[i].promotionID]; ok {
					result.Career[i].Promotion = &record
				}
			}
		}
	}
	return result, nil
}

func (s *Service) adminProfile(ctx context.Context, row store.GetEmployeeRow, hasHistory bool) (*adminProfile, error) {
	salary, err := s.queries.GetEmployeeSalary(ctx, row.ID)
	if err != nil {
		return nil, fmt.Errorf("buscar salário: %w", err)
	}
	teams, err := s.queries.ListTeamsLedBy(ctx, row.ID)
	if err != nil {
		return nil, fmt.Errorf("listar times liderados: %w", err)
	}
	admin := &adminProfile{
		UserID: row.UserID, Email: row.Email, HasPassword: row.HasPassword, BaseSalaryCents: salary,
		TeamID: idOrNil(row.TeamID), PositionID: row.PositionID, CanChangePosition: !hasHistory,
		LeadsTeams: make([]idName, len(teams)),
	}
	for i, team := range teams {
		admin.LeadsTeams[i] = idName{ID: team.ID, Name: team.Name}
	}
	return admin, nil
}

// options devolve os times e cargos do formulário, sem os salários.
func (s *Service) options(ctx context.Context) (optionsResponse, error) {
	teams, err := s.queries.ListTeamOptions(ctx)
	if err != nil {
		return optionsResponse{}, fmt.Errorf("listar times: %w", err)
	}
	positions, err := s.queries.ListPositionOptions(ctx)
	if err != nil {
		return optionsResponse{}, fmt.Errorf("listar cargos: %w", err)
	}
	options := optionsResponse{
		Teams: make([]teamOption, len(teams)), Positions: make([]positionOption, len(positions)),
	}
	for i, team := range teams {
		options.Teams[i] = teamOption{ID: team.ID, Name: team.Name, Department: team.DepartmentName}
	}
	for i, p := range positions {
		options.Positions[i] = positionOption{ID: p.ID, Title: p.Title, Level: p.Level}
	}
	return options, nil
}

func reviewsOf(rows []store.ListEmployeeReviewsRow) []review {
	list := make([]review, len(rows))
	for i, r := range rows {
		list[i] = review{
			ID: r.ID, Date: httpapi.Date(r.ReviewDate.Time), Score: r.Score, Reviewer: r.ReviewerName,
			Deliveries: r.Deliveries, Strengths: r.Strengths, Improvements: r.Improvements,
		}
	}
	return list
}

func pendingOf(rows []store.ListEmployeeReviewsRow, location *time.Location) []pendingReview {
	list := make([]pendingReview, len(rows))
	for i, r := range rows {
		list[i] = pendingReview{
			Date: httpapi.Date(r.ReviewDate.Time), VisibleFrom: reviews.VisibleFrom(r.CreatedAt.Time).In(location),
		}
	}
	return list
}

// careerOf monta a trajetória, do cargo atual ao da admissão.
func careerOf(
	title string, level store.PositionLevel, hireDate time.Time, promotions []store.ListEmployeePromotionsRow,
) []careerStep {
	steps := make([]careerStep, 0, len(promotions)+1)
	var until *httpapi.Date
	for _, p := range promotions {
		steps = append(steps, careerStep{
			Title: p.NewTitle, Level: p.NewLevel, Since: httpapi.Date(p.EffectiveDate.Time), Until: until,
			Justification: &p.Justification, promotionID: p.ID,
		})
		dayBefore := httpapi.Date(p.EffectiveDate.Time.AddDate(0, 0, -1))
		until = &dayBefore
	}
	first := careerStep{Title: title, Level: level, Since: httpapi.Date(hireDate), Until: until}
	if len(promotions) > 0 {
		oldest := promotions[len(promotions)-1]
		first.Title, first.Level = oldest.OldTitle, oldest.OldLevel
	}
	return append(steps, first)
}

func (s *Service) today() time.Time {
	return reviews.DateOf(time.Now().In(s.location))
}

func dateOrNil(date pgtype.Date) *time.Time {
	if !date.Valid {
		return nil
	}
	return &date.Time
}

func textOrNil(text pgtype.Text) *string {
	if !text.Valid {
		return nil
	}
	return &text.String
}

func idOrNil(id pgtype.Int8) *int64 {
	if !id.Valid {
		return nil
	}
	return &id.Int64
}
