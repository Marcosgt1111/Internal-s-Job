package dashboard

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"internaljobsite/internal/accounts"
	"internaljobsite/internal/platform/httpapi"
	"internaljobsite/internal/promotions"
	"internaljobsite/internal/reviews"
	"internaljobsite/internal/store"
)

type Service struct {
	queries  *store.Queries
	location *time.Location
}

func NewService(pool *pgxpool.Pool, location *time.Location) *Service {
	return &Service{queries: store.New(pool), location: location}
}

// dashboard resume as pessoas que viewer pode ver, sem contar a própria.
func (s *Service) dashboard(ctx context.Context, viewer accounts.Viewer) (response, error) {
	rows, err := s.queries.ListDashboardPeople(ctx, store.ListDashboardPeopleParams{
		IsAdmin: viewer.IsAdmin, ViewerEmployeeID: viewer.EmployeeID,
	})
	if err != nil {
		return response{}, fmt.Errorf("listar pessoas do painel: %w", err)
	}
	teams, err := s.queries.ListTeamsLedBy(ctx, viewer.EmployeeID)
	if err != nil {
		return response{}, fmt.Errorf("listar times liderados: %w", err)
	}

	today := reviews.DateOf(time.Now().In(s.location))
	result := response{
		Today: httpapi.Date(today), TeamsLed: len(teams), Levels: map[store.PositionLevel]int{},
		Upcoming: []upcoming{}, Ready: []ready{},
		ReadyRule: promotions.Rule,
	}
	departments := map[int64]bool{}
	for _, row := range rows {
		result.Totals.Active++
		result.Levels[row.Level]++
		if row.DepartmentID.Valid {
			departments[row.DepartmentID.Int64] = true
		}

		subject := reviews.Subject{EmployeeID: row.ID, IsActive: true, LeaderID: row.LeaderID.Int64, HireDate: row.HireDate.Time}
		if row.LastReviewDate.Valid {
			subject.LastReview = &row.LastReviewDate.Time
		}
		next := reviews.NextFeedbackFor(subject.HireDate, subject.LastReview, today)
		switch next.Status {
		case reviews.StatusOverdue:
			result.Totals.Overdue++
		case reviews.StatusDueSoon:
			result.Totals.DueSoon++
		case reviews.StatusOK:
			result.Totals.OK++
		}
		if next.Status != reviews.StatusOK {
			person := upcoming{
				ID: row.ID, Name: row.FullName, Title: row.Title, Level: row.Level, Team: textOrNil(row.TeamName),
				CanReview: reviews.NewReviewWindow(viewer, subject, today) != nil, NextFeedback: next,
			}
			if row.LeaderID.Int64 != row.ID {
				person.Leader = textOrNil(row.LeaderName)
			}
			result.Upcoming = append(result.Upcoming, person)
		}

		level, hasNext := promotions.NextLevel(row.Level)
		missing := promotions.Missing(row.Level, row.LevelSince.Time, row.LevelReviewCount, row.LevelAverageScore, today)
		if hasNext && len(missing) == 0 {
			result.Ready = append(result.Ready, ready{
				ID: row.ID, Name: row.FullName, Team: textOrNil(row.TeamName), Level: row.Level, NextLevel: level,
				AverageScore: math.Round(row.LevelAverageScore*10) / 10, CanPromote: viewer.IsAdmin,
			})
		}
	}
	result.Departments = len(departments)

	// A consulta já vem em ordem de nome, que decide os empates.
	slices.SortStableFunc(result.Upcoming, func(a, b upcoming) int {
		return cmp.Compare(a.NextFeedback.DaysUntilDue, b.NextFeedback.DaysUntilDue)
	})
	result.Upcoming = result.Upcoming[:min(len(result.Upcoming), maxUpcoming)]
	slices.SortStableFunc(result.Ready, func(a, b ready) int {
		return cmp.Compare(b.AverageScore, a.AverageScore)
	})
	return result, nil
}

func textOrNil(text pgtype.Text) *string {
	if !text.Valid {
		return nil
	}
	return &text.String
}
