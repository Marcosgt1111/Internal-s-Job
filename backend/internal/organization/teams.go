package organization

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"internaljobsite/internal/platform/httpapi"
	"internaljobsite/internal/store"
)

func (s *Service) createTeam(ctx context.Context, c change, body newTeamRequest) (int64, error) {
	name, err := cleanName(body.Name)
	if err != nil {
		return 0, err
	}
	var details changeDetails
	if body.LeaderID != nil {
		details = changeDetails{Fields: []string{"leader"}, Leader: &idChange{To: body.LeaderID}}
	}
	return s.create(ctx, c, details, func(q *store.Queries) (int64, error) {
		if err := lockLeader(ctx, q, body.LeaderID); err != nil {
			return 0, err
		}
		return q.CreateTeam(ctx, store.CreateTeamParams{
			DepartmentID: body.DepartmentID, Name: name, LeaderID: optionalID(body.LeaderID),
		})
	})
}

// updateTeam renomeia, muda de departamento e define, troca ou remove o líder. A troca vale na
// requisição seguinte de cada pessoa: quem vê e quem avalia sai sempre de teams.leader_id.
func (s *Service) updateTeam(ctx context.Context, c change, id int64, body teamRequest) error {
	name, err := cleanName(body.Name)
	if err != nil {
		return err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		current, err := q.GetTeam(ctx, id)
		if err != nil {
			return notFoundOr(err)
		}
		if err := checkSeen(current.UpdatedAt, body.UpdatedAt); err != nil {
			return err
		}
		newLeader := optionalID(body.LeaderID)
		var details changeDetails
		if current.Name != name {
			details.Fields = append(details.Fields, "name")
		}
		if current.DepartmentID != body.DepartmentID {
			details.Fields = append(details.Fields, "department")
			details.Department = &idChange{From: &current.DepartmentID, To: &body.DepartmentID}
		}
		if current.LeaderID != newLeader {
			details.Fields = append(details.Fields, "leader")
			details.Leader = &idChange{To: body.LeaderID}
			if current.LeaderID.Valid {
				details.Leader.From = &current.LeaderID.Int64
			}
			if err := lockLeader(ctx, q, body.LeaderID); err != nil {
				return err
			}
		}
		if len(details.Fields) == 0 {
			return nil
		}
		err = savedOne(q.UpdateTeam(ctx, store.UpdateTeamParams{
			ID: id, DepartmentID: body.DepartmentID, Name: name, LeaderID: newLeader, SeenAt: timestamp(body.UpdatedAt),
		}))
		if err != nil {
			return err
		}
		return c.audit(ctx, q, "updated", id, details)
	})
	if err != nil {
		return fmt.Errorf("editar time: %w", constraintError(err))
	}
	return nil
}

func (s *Service) deleteTeam(ctx context.Context, c change, id int64) error {
	return s.remove(ctx, c, id, ErrTeamInUse,
		func(q *store.Queries) func(context.Context, int64) (int64, error) { return q.DeleteTeam })
}

// lockLeader confere se a pessoa pode liderar: basta a conta estar ativa. Trava antes o cadastro e
// depois a conta, a mesma ordem da edição de colaboradores, para as duas não se bloquearem.
func lockLeader(ctx context.Context, q *store.Queries, id *int64) error {
	if id == nil {
		return nil
	}
	person, err := q.LockEmployee(ctx, *id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrUnknownOption
	}
	if err != nil {
		return err
	}
	isActive, err := q.LockUserActive(ctx, person.UserID)
	if err != nil {
		return err
	}
	if !isActive {
		return httpapi.InvalidField("invalid_leader", "A conta desta pessoa está desativada. Escolha outra.")
	}
	return nil
}

func optionalID(id *int64) pgtype.Int8 {
	if id == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *id, Valid: true}
}
