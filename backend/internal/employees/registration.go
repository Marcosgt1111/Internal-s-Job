package employees

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"internaljobsite/internal/accounts"
	"internaljobsite/internal/platform/httpapi"
	"internaljobsite/internal/store"
)

// registration são os dados do formulário, já conferidos.
type registration struct {
	name, email, studyArea, specialization string
	hireDate                               pgtype.Date
	teamID                                 pgtype.Int8
	positionID                             int64
}

// create cadastra a pessoa com uma conta sem senha. O convite é gerado depois, em Acessos.
func (s *Service) create(
	ctx context.Context, adminID int64, body employeeRequest, client accounts.Client,
) (id int64, err error) {
	data, err := s.parse(body)
	if err != nil {
		return 0, err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		userID, err := q.CreateUser(ctx, data.email)
		if err != nil {
			return err
		}
		id, err = q.CreateEmployee(ctx, store.CreateEmployeeParams{
			UserID: userID, TeamID: data.teamID, PositionID: data.positionID, FullName: data.name,
			HireDate: data.hireDate, StudyArea: data.studyArea, Specialization: data.specialization,
		})
		if err != nil {
			return err
		}
		return audit(ctx, q, "employee.created", adminID, id, client, nil)
	})
	if err != nil {
		return 0, fmt.Errorf("cadastrar colaborador: %w", constraintError(err))
	}
	return id, nil
}

// update altera o cadastro. O cargo só pode ser corrigido enquanto não há feedback nem
// promoção: depois disso, a mudança precisa ficar na trajetória. Quem sai de um time que
// lidera deixa esse time sem líder.
func (s *Service) update(
	ctx context.Context, adminID, id int64, body employeeRequest, client accounts.Client,
) error {
	data, err := s.parse(body)
	if err != nil {
		return err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		current, err := q.LockEmployee(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		details := changesOf(current, data)
		if len(details.Fields) == 0 {
			return nil
		}
		if slices.Contains(details.Fields, "hireDate") {
			first, err := q.FirstPromotionDate(ctx, id)
			if err != nil {
				return err
			}
			if first.Valid && !data.hireDate.Time.Before(first.Time) {
				return httpapi.InvalidField("invalid_hire_date", fmt.Sprintf(
					"A admissão precisa ser anterior à primeira promoção, de %s.", first.Time.Format("02/01/2006")))
			}
		}
		if details.Position != nil {
			locked, err := q.HasCareerHistory(ctx, id)
			if err != nil {
				return err
			}
			if locked {
				return ErrPositionLocked
			}
		}
		if details.Team != nil && current.TeamID.Valid {
			released, err := q.ReleaseTeamLeader(ctx, store.ReleaseTeamLeaderParams{
				TeamID: current.TeamID.Int64, EmployeeID: id,
			})
			if err != nil {
				return err
			}
			if released > 0 {
				details.TeamsWithoutLeader = []int64{current.TeamID.Int64}
			}
		}
		err = q.UpdateEmployee(ctx, store.UpdateEmployeeParams{
			ID: id, TeamID: data.teamID, PositionID: data.positionID, FullName: data.name,
			HireDate: data.hireDate, StudyArea: data.studyArea, Specialization: data.specialization,
		})
		if err != nil {
			return err
		}
		if data.email != current.Email {
			err := q.UpdateUserEmail(ctx, store.UpdateUserEmailParams{ID: current.UserID, Email: data.email})
			if err != nil {
				return err
			}
		}
		encoded, err := json.Marshal(details)
		if err != nil {
			return err
		}
		return audit(ctx, q, "employee.updated", adminID, id, client, encoded)
	})
	if err != nil {
		return fmt.Errorf("editar colaborador: %w", constraintError(err))
	}
	return nil
}

// updateDetails vai para a auditoria, que a aplicação não apaga: só nomes de campos e ids.
type updateDetails struct {
	Fields             []string  `json:"fields"`
	Team               *idChange `json:"team,omitempty"`
	Position           *idChange `json:"position,omitempty"`
	TeamsWithoutLeader []int64   `json:"teamsWithoutLeader,omitempty"`
}

type idChange struct {
	From *int64 `json:"from"`
	To   *int64 `json:"to"`
}

func changesOf(old store.LockEmployeeRow, data registration) updateDetails {
	var details updateDetails
	for _, field := range []struct {
		name    string
		changed bool
	}{
		{"name", old.FullName != data.name},
		{"email", old.Email != data.email},
		{"hireDate", !old.HireDate.Time.Equal(data.hireDate.Time)},
		{"studyArea", old.StudyArea != data.studyArea},
		{"specialization", old.Specialization != data.specialization},
		{"team", old.TeamID != data.teamID},
		{"position", old.PositionID != data.positionID},
	} {
		if field.changed {
			details.Fields = append(details.Fields, field.name)
		}
	}
	if old.TeamID != data.teamID {
		details.Team = &idChange{From: idOrNil(old.TeamID), To: idOrNil(data.teamID)}
	}
	if old.PositionID != data.positionID {
		details.Position = &idChange{From: &old.PositionID, To: &data.positionID}
	}
	return details
}

func (s *Service) parse(body employeeRequest) (registration, error) {
	data := registration{
		name: strings.TrimSpace(body.Name), email: accounts.NormalizeEmail(body.Email),
		studyArea: strings.TrimSpace(body.StudyArea), specialization: strings.TrimSpace(body.Specialization),
		positionID: body.PositionID,
	}
	if data.name == "" || !isShortText(data.name) {
		return registration{}, httpapi.InvalidField("invalid_name", "Informe o nome, com até 120 caracteres.")
	}
	address, err := mail.ParseAddress(data.email)
	if err != nil || address.Address != data.email || len(data.email) > maxEmailBytes {
		return registration{}, httpapi.InvalidField("invalid_email", "Informe um e-mail válido.")
	}
	hireDate, err := time.Parse(time.DateOnly, body.HireDate)
	if err != nil || hireDate.Before(oldestHireDate) || hireDate.After(s.today().Add(maxHireAhead)) {
		return registration{}, httpapi.InvalidField(
			"invalid_hire_date", "Informe uma data de admissão válida, no máximo um ano à frente.",
		)
	}
	data.hireDate = pgtype.Date{Time: hireDate, Valid: true}
	if !isShortText(data.studyArea) {
		return registration{}, httpapi.InvalidField("invalid_study_area", "Use até 120 caracteres.")
	}
	if !isShortText(data.specialization) {
		return registration{}, httpapi.InvalidField("invalid_specialization", "Use até 120 caracteres.")
	}
	if body.TeamID != nil {
		data.teamID = pgtype.Int8{Int64: *body.TeamID, Valid: true}
	}
	return data, nil
}

func isShortText(text string) bool {
	return utf8.RuneCountInString(text) <= maxTextRunes && !strings.ContainsFunc(text, unicode.IsControl)
}

// constraintError traduz as restrições do banco que a pessoa pode resolver.
func constraintError(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}
	switch pgErr.ConstraintName {
	case "users_email_key":
		return ErrEmailTaken
	case "employees_team_id_fkey", "employees_position_id_fkey":
		return ErrUnknownOption
	}
	return err
}

func audit(
	ctx context.Context, q *store.Queries, action string, adminID, id int64, client accounts.Client, details []byte,
) error {
	return q.CreateAuditEntry(ctx, store.CreateAuditEntryParams{
		ActorUserID: pgtype.Int8{Int64: adminID, Valid: true}, Action: action, Entity: "employee",
		EntityID: pgtype.Int8{Int64: id, Valid: true}, Ip: client.IP, Details: details,
	})
}
