package organization

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"internaljobsite/internal/store"
)

// createPosition cria um cargo em um nível. Se o cargo já existe em outro nível, vale a grafia
// dele: a trilha reúne os níveis pelo nome.
func (s *Service) createPosition(ctx context.Context, c change, body newPositionRequest) (int64, error) {
	title, err := cleanName(body.Title)
	if err != nil {
		return 0, err
	}
	if err := checkLevel(body.Level); err != nil {
		return 0, err
	}
	if err := checkSalary(body.BaseSalaryCents); err != nil {
		return 0, err
	}
	return s.create(ctx, c, changeDetails{}, func(q *store.Queries) (int64, error) {
		if err := q.LockPositions(ctx); err != nil {
			return 0, err
		}
		existing, err := q.FindPositionTitle(ctx, title)
		if err == nil {
			title = existing
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return 0, err
		}
		return q.CreatePosition(ctx, store.CreatePositionParams{
			Title: title, Level: body.Level, BaseSalaryCents: body.BaseSalaryCents,
		})
	})
}

// changeSalary vale na hora para todas as pessoas do cargo. O valor anterior não é guardado, nem
// na auditoria.
func (s *Service) changeSalary(ctx context.Context, c change, id int64, body salaryRequest) error {
	if err := checkSalary(body.BaseSalaryCents); err != nil {
		return err
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		current, err := q.GetPosition(ctx, id)
		if err != nil {
			return notFoundOr(err)
		}
		if err := checkSeen(current.UpdatedAt, body.UpdatedAt); err != nil {
			return err
		}
		if current.BaseSalaryCents == body.BaseSalaryCents {
			return nil
		}
		err = savedOne(q.UpdatePositionSalary(ctx, store.UpdatePositionSalaryParams{
			ID: id, BaseSalaryCents: body.BaseSalaryCents, SeenAt: timestamp(body.UpdatedAt),
		}))
		if err != nil {
			return err
		}
		return c.audit(ctx, q, "updated", id, changeDetails{Fields: []string{"baseSalary"}})
	})
	if err != nil {
		return fmt.Errorf("alterar remuneração: %w", err)
	}
	return nil
}

func (s *Service) deletePosition(ctx context.Context, c change, id int64) error {
	return s.remove(ctx, c, id, ErrPositionInUse,
		func(q *store.Queries) func(context.Context, int64) (int64, error) { return q.DeletePosition })
}
