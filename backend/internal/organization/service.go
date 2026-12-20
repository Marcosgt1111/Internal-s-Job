package organization

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"internaljobsite/internal/accounts"
	"internaljobsite/internal/store"
)

type Service struct {
	pool    *pgxpool.Pool
	queries *store.Queries
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, queries: store.New(pool)}
}

// overview mostra a empresa toda a administradores e líderes. Nomes de líderes, salários e o que
// serve para editar só entram na resposta de administradores.
func (s *Service) overview(ctx context.Context, viewer accounts.Viewer) (response, error) {
	departments, err := s.queries.ListDepartments(ctx)
	if err != nil {
		return response{}, fmt.Errorf("listar departamentos: %w", err)
	}
	teams, err := s.queries.ListOrganizationTeams(ctx)
	if err != nil {
		return response{}, fmt.Errorf("listar times: %w", err)
	}
	withoutTeam, err := s.queries.CountPeopleWithoutTeam(ctx)
	if err != nil {
		return response{}, fmt.Errorf("contar pessoas sem time: %w", err)
	}
	positions, err := s.positions(ctx, viewer)
	if err != nil {
		return response{}, err
	}

	result := response{
		People: withoutTeam, PeopleWithoutTeam: withoutTeam,
		Departments: make([]department, len(departments)), Positions: positions,
	}
	index := map[int64]*department{}
	for i, row := range departments {
		result.Departments[i] = department{ID: row.ID, Name: row.Name, Teams: []team{}}
		if viewer.IsAdmin {
			result.Departments[i].UpdatedAt = &row.UpdatedAt.Time
		}
		index[row.ID] = &result.Departments[i]
	}
	for _, row := range teams {
		parent, found := index[row.DepartmentID]
		if !found {
			continue // departamento criado entre as duas consultas
		}
		item := team{
			ID: row.ID, Name: row.Name, People: row.People,
			LedByMe: row.LeaderID.Valid && row.LeaderID.Int64 == viewer.EmployeeID,
		}
		if viewer.IsAdmin {
			item.Admin = &adminTeam{UpdatedAt: row.UpdatedAt.Time}
			if row.LeaderID.Valid {
				item.Admin.Leader = &leader{ID: row.LeaderID.Int64, Name: row.LeaderName.String}
			}
		}
		parent.Teams = append(parent.Teams, item)
		parent.People += row.People
		result.People += row.People
	}
	// A consulta já vem em ordem de nome, que decide os empates.
	slices.SortStableFunc(result.Departments, func(a, b department) int { return cmp.Compare(b.People, a.People) })
	return result, nil
}

func (s *Service) positions(ctx context.Context, viewer accounts.Viewer) ([]position, error) {
	rows, err := s.queries.ListPositionLevels(ctx)
	if err != nil {
		return nil, fmt.Errorf("listar cargos: %w", err)
	}
	salaries := map[int64]int64{}
	if viewer.IsAdmin {
		list, err := s.queries.ListPositionSalaries(ctx)
		if err != nil {
			return nil, fmt.Errorf("listar remunerações: %w", err)
		}
		for _, row := range list {
			salaries[row.ID] = row.BaseSalaryCents
		}
	}
	result := []position{}
	for _, row := range rows {
		level := positionLevel{Level: row.Level, People: row.People}
		if viewer.IsAdmin {
			level.Admin = &adminPosition{ID: row.ID, BaseSalaryCents: salaries[row.ID], UpdatedAt: row.UpdatedAt.Time}
		}
		if last := len(result) - 1; last >= 0 && result[last].Title == row.Title {
			result[last].Levels = append(result[last].Levels, level)
		} else {
			result = append(result, position{Title: row.Title, Levels: []positionLevel{level}})
		}
	}
	return result, nil
}

// change é quem fez a mudança e o que vai para a auditoria: só ids e nomes de campos.
type change struct {
	adminID int64
	client  accounts.Client
	entity  string
}

type changeDetails struct {
	Fields     []string  `json:"fields"`
	Department *idChange `json:"department,omitempty"`
	Leader     *idChange `json:"leader,omitempty"`
}

type idChange struct {
	From *int64 `json:"from"`
	To   *int64 `json:"to"`
}

func (c change) audit(ctx context.Context, q *store.Queries, action string, id int64, details any) error {
	encoded, err := json.Marshal(details)
	if err != nil {
		return err
	}
	return q.CreateAuditEntry(ctx, store.CreateAuditEntryParams{
		ActorUserID: pgtype.Int8{Int64: c.adminID, Valid: true}, Action: c.entity + "." + action, Entity: c.entity,
		EntityID: pgtype.Int8{Int64: id, Valid: true}, Ip: c.client.IP, Details: encoded,
	})
}

// create grava um item novo e a auditoria na mesma transação.
func (s *Service) create(
	ctx context.Context, c change, details changeDetails, insert func(q *store.Queries) (int64, error),
) (id int64, err error) {
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		if id, err = insert(q); err != nil {
			return err
		}
		if details.Leader == nil {
			return c.audit(ctx, q, "created", id, struct{}{})
		}
		return c.audit(ctx, q, "created", id, details)
	})
	if err != nil {
		return 0, fmt.Errorf("criar %s: %w", c.entity, constraintError(err))
	}
	return id, nil
}

// remove só apaga o que está vazio: as chaves estrangeiras do banco recusam o resto, mesmo que
// alguém entre no time no mesmo instante.
func (s *Service) remove(
	ctx context.Context, c change, id int64, inUse error,
	remove func(q *store.Queries) func(context.Context, int64) (int64, error),
) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		rows, err := remove(q)(ctx, id)
		if err != nil {
			return err
		}
		if rows == 0 {
			return ErrNotFound
		}
		return c.audit(ctx, q, "deleted", id, struct{}{})
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == foreignKeyViolation || pgErr.Code == restrictViolation) {
		err = inUse
	}
	if err != nil {
		return fmt.Errorf("excluir %s: %w", c.entity, err)
	}
	return nil
}

const (
	foreignKeyViolation = "23503"
	restrictViolation   = "23001"
)

// checkSeen recusa a edição quando o item mudou depois que a pessoa abriu o formulário.
func checkSeen(updatedAt pgtype.Timestamptz, seen time.Time) error {
	if !updatedAt.Time.Equal(seen) {
		return ErrStale
	}
	return nil
}

// savedOne confere um update que exige a versão vista: nenhuma linha quer dizer que outra pessoa
// salvou entre a leitura e a gravação.
func savedOne(rows int64, err error) error {
	if err == nil && rows == 0 {
		return ErrStale
	}
	return err
}

func notFoundOr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func timestamp(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

// constraintError traduz as restrições do banco que a pessoa pode resolver.
func constraintError(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}
	switch pgErr.ConstraintName {
	case "departments_name_key", "departments_name_key_idx", "teams_department_id_name_key", "teams_name_key_idx":
		return ErrNameTaken
	case "positions_title_level_key", "positions_title_key_idx":
		return ErrPositionTaken
	case "teams_department_id_fkey", "teams_leader_id_fkey":
		return ErrUnknownOption
	}
	return err
}
