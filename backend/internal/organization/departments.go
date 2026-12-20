package organization

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"internaljobsite/internal/store"
)

func (s *Service) createDepartment(ctx context.Context, c change, body newDepartmentRequest) (int64, error) {
	name, err := cleanName(body.Name)
	if err != nil {
		return 0, err
	}
	return s.create(ctx, c, changeDetails{}, func(q *store.Queries) (int64, error) {
		return q.CreateDepartment(ctx, name)
	})
}

func (s *Service) renameDepartment(ctx context.Context, c change, id int64, body departmentRequest) error {
	name, err := cleanName(body.Name)
	if err != nil {
		return err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		current, err := q.GetDepartment(ctx, id)
		if err != nil {
			return notFoundOr(err)
		}
		if err := checkSeen(current.UpdatedAt, body.UpdatedAt); err != nil {
			return err
		}
		if current.Name == name {
			return nil
		}
		err = savedOne(q.UpdateDepartment(ctx, store.UpdateDepartmentParams{
			ID: id, Name: name, SeenAt: timestamp(body.UpdatedAt),
		}))
		if err != nil {
			return err
		}
		return c.audit(ctx, q, "updated", id, changeDetails{Fields: []string{"name"}})
	})
	if err != nil {
		return fmt.Errorf("renomear departamento: %w", constraintError(err))
	}
	return nil
}

func (s *Service) deleteDepartment(ctx context.Context, c change, id int64) error {
	return s.remove(ctx, c, id, ErrDepartmentInUse,
		func(q *store.Queries) func(context.Context, int64) (int64, error) { return q.DeleteDepartment })
}
