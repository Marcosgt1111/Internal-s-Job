package promotions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"internaljobsite/internal/accounts"
	"internaljobsite/internal/platform/httpapi"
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

// evaluate monta a tela de avaliação. A rota já é só de administradores; aqui ficam as regras
// que dependem da pessoa.
func (s *Service) evaluate(ctx context.Context, viewer accounts.Viewer, employeeID int64) (evaluation, error) {
	subject, err := s.queries.GetPromotionSubject(ctx, employeeID)
	if err != nil {
		return evaluation{}, notFoundOr(err)
	}
	// A própria avaliação mostraria notas ainda em correção e a justificativa de outras promoções.
	if subject.UserID == viewer.UserID {
		return evaluation{}, ErrSelf
	}
	if !subject.IsActive {
		return evaluation{}, ErrInactive
	}
	reviewRows, err := s.queries.ListEmployeeReviews(ctx, employeeID)
	if err != nil {
		return evaluation{}, fmt.Errorf("listar feedbacks: %w", err)
	}
	history, err := s.queries.ListEmployeePromotions(ctx, employeeID)
	if err != nil {
		return evaluation{}, fmt.Errorf("listar promoções: %w", err)
	}
	positions, err := s.queries.ListPromotionPositions(ctx)
	if err != nil {
		return evaluation{}, fmt.Errorf("listar cargos: %w", err)
	}

	today := s.today()
	hire := subject.HireDate.Time
	since, levelSince := hire, hire
	var lastPromotion *time.Time
	if len(history) > 0 {
		since = history[0].EffectiveDate.Time
		lastPromotion = &since
	}
	levelChanged := false
	for _, p := range history {
		if p.OldLevel != p.NewLevel {
			levelSince, levelChanged = p.EffectiveDate.Time, true
			break
		}
	}

	currentFacts := positionFacts{id: subject.PositionID, level: subject.Level, salaryCents: subject.BaseSalaryCents}
	result := evaluation{
		Employee: person{
			ID: subject.ID, Name: subject.FullName, Team: textOrNil(subject.TeamName),
			Department: textOrNil(subject.DepartmentName), HireDate: httpapi.Date(hire),
		},
		Current: current{
			positionView: positionView{
				ID: subject.PositionID, Title: subject.Title, Level: subject.Level,
				BaseSalaryCents: subject.BaseSalaryCents, UpdatedAt: subject.PositionUpdatedAt.Time,
			},
			Since: httpapi.Date(since), LevelSince: httpapi.Date(levelSince),
		},
		Options:    []option{},
		DateWindow: dateWindow(hire, lastPromotion, today),
	}
	for _, p := range positions {
		kind, ok := kindOf(currentFacts, positionFacts{id: p.ID, level: p.Level, salaryCents: p.BaseSalaryCents})
		if ok {
			result.Options = append(result.Options, option{
				positionView: positionView{
					ID: p.ID, Title: p.Title, Level: p.Level, BaseSalaryCents: p.BaseSalaryCents, UpdatedAt: p.UpdatedAt.Time,
				},
				Kind: kind,
			})
		}
	}

	// No nível atual. O feedback do dia da promoção conta no nível anterior, como no Painel.
	var scores []int16
	dates := make([]time.Time, len(reviewRows))
	var sum float64
	for i, r := range reviewRows {
		dates[i] = r.ReviewDate.Time
		if !levelChanged || r.ReviewDate.Time.After(levelSince) {
			scores = append(scores, r.Score)
			sum += float64(r.Score)
		}
	}
	average := 0.0
	if len(scores) > 0 {
		average = sum / float64(len(scores))
		result.Evidence.AverageScore = round(average, 2)
	}
	result.Evidence.ReviewCount = len(scores)
	result.Evidence.Trend = trendOf(scores)
	result.Evidence.RecordedReviews = len(reviewRows)
	result.Evidence.LateGaps = lateGaps(dates)
	result.Evidence.NextFeedback = reviews.NextFeedbackFor(hire, reviews.LastDate(reviewRows), today)
	result.Evidence.Missing = Missing(subject.Level, levelSince, int64(len(scores)), average, today)
	result.Evidence.ReadyRule = Rule
	return result, nil
}

// create registra a promoção e muda o cargo da pessoa na mesma transação. Tudo o que a decisão
// usou é conferido de novo aqui, com as linhas travadas: a tela pode estar aberta há horas.
func (s *Service) create(
	ctx context.Context, viewer accounts.Viewer, employeeID int64, body promotionRequest, client accounts.Client,
) (id int64, err error) {
	date, err := time.Parse(time.DateOnly, body.EffectiveDate)
	if err != nil {
		return 0, httpapi.InvalidField("invalid_date", "Informe a data de vigência.")
	}
	justification := reviews.CleanText(body.Justification)
	if isBlank(justification) {
		return 0, httpapi.InvalidField("invalid_justification", "A justificativa é obrigatória.")
	}
	if utf8.RuneCountInString(justification) > maxJustificationRunes {
		return 0, httpapi.InvalidField("invalid_justification", "Use até 4.000 caracteres.")
	}

	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		if _, err := q.LockEmployee(ctx, employeeID); err != nil {
			return notFoundOr(err)
		}
		subject, err := q.GetPromotionSubject(ctx, employeeID)
		if err != nil {
			return notFoundOr(err)
		}
		if subject.UserID == viewer.UserID {
			return ErrSelf
		}
		active, err := q.LockPromotionUser(ctx, subject.UserID)
		if err != nil {
			return err
		}
		if !active {
			return ErrInactive
		}
		if subject.PositionID != body.CurrentPositionID {
			return ErrStale
		}
		currentPosition, err := q.LockPromotionPosition(ctx, subject.PositionID)
		if err != nil {
			return err
		}
		proposed, err := q.LockPromotionPosition(ctx, body.PositionID)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpapi.InvalidField("invalid_position", "Escolha um dos cargos da lista.")
		}
		if err != nil {
			return err
		}
		if !currentPosition.UpdatedAt.Time.Equal(body.CurrentUpdatedAt) ||
			!proposed.UpdatedAt.Time.Equal(body.ProposedUpdatedAt) {
			return ErrStale
		}
		kind, ok := kindOf(
			positionFacts{id: currentPosition.ID, level: currentPosition.Level, salaryCents: currentPosition.BaseSalaryCents},
			positionFacts{id: proposed.ID, level: proposed.Level, salaryCents: proposed.BaseSalaryCents},
		)
		if !ok {
			return httpapi.InvalidField("invalid_position",
				"Escolha um cargo diferente do atual, de nível igual ou superior e com remuneração igual ou maior.")
		}
		var lastDate *time.Time
		last, err := q.GetLastPromotion(ctx, employeeID)
		switch {
		case err == nil:
			lastDate = &last.EffectiveDate.Time
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		}
		window := dateWindow(subject.HireDate.Time, lastDate, s.today())
		if window == nil {
			return ErrNoDate
		}
		if err := checkDate(*window, date); err != nil {
			return err
		}
		id, err = q.CreatePromotion(ctx, store.CreatePromotionParams{
			EmployeeID: employeeID, OldPositionID: currentPosition.ID, NewPositionID: proposed.ID,
			EffectiveDate: pgtype.Date{Time: date, Valid: true}, Justification: justification,
			PromotedByUserID: pgtype.Int8{Int64: viewer.UserID, Valid: true},
			OldSalaryCents:   pgtype.Int8{Int64: currentPosition.BaseSalaryCents, Valid: true},
			NewSalaryCents:   pgtype.Int8{Int64: proposed.BaseSalaryCents, Valid: true},
		})
		if err != nil {
			return err
		}
		err = q.SetEmployeePosition(ctx, store.SetEmployeePositionParams{ID: employeeID, PositionID: proposed.ID})
		if err != nil {
			return err
		}
		return audit(ctx, q, "promotion.created", viewer, id, client, auditDetails{
			EmployeeID: employeeID, FromPositionID: currentPosition.ID, ToPositionID: proposed.ID, Kind: kind,
		})
	})
	if err != nil {
		return 0, fmt.Errorf("registrar promoção: %w", constraintError(err))
	}
	return id, nil
}

// cancel anula a última promoção da pessoa, dentro de cancelPeriod, e devolve o cargo anterior.
// O registro continua no banco, ao lado da anulação.
func (s *Service) cancel(
	ctx context.Context, viewer accounts.Viewer, promotionID int64, body cancelRequest, client accounts.Client,
) error {
	reason := reviews.CleanText(body.Reason)
	if isBlank(reason) {
		return httpapi.InvalidField("invalid_reason", "Diga por que a promoção está sendo anulada.")
	}
	if utf8.RuneCountInString(reason) > maxReasonRunes {
		return httpapi.InvalidField("invalid_reason", "Use até 1.000 caracteres.")
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		employeeID, err := q.GetPromotionEmployeeID(ctx, promotionID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPromotionGone
		}
		if err != nil {
			return err
		}
		if _, err := q.LockEmployee(ctx, employeeID); err != nil {
			return err
		}
		subject, err := q.GetPromotionSubject(ctx, employeeID)
		if err != nil {
			return err
		}
		if subject.UserID == viewer.UserID {
			return ErrSelf
		}
		last, err := q.GetLastPromotion(ctx, employeeID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotCancelable
		}
		if err != nil {
			return err
		}
		if last.ID != promotionID || CancelUntil(last.CreatedAt.Time, time.Now()) == nil ||
			subject.PositionID != last.NewPositionID {
			return ErrNotCancelable
		}
		err = q.CreatePromotionCancellation(ctx, store.CreatePromotionCancellationParams{
			PromotionID: promotionID, CancelledByUserID: viewer.UserID, Reason: reason,
		})
		if err != nil {
			return err
		}
		err = q.SetEmployeePosition(ctx, store.SetEmployeePositionParams{ID: employeeID, PositionID: last.OldPositionID})
		if err != nil {
			return err
		}
		return audit(ctx, q, "promotion.cancelled", viewer, promotionID, client, auditDetails{
			EmployeeID: employeeID, FromPositionID: last.NewPositionID, ToPositionID: last.OldPositionID,
		})
	})
	if err != nil {
		return fmt.Errorf("anular promoção: %w", constraintError(err))
	}
	return nil
}

// CancelUntil devolve até quando uma promoção registrada em registeredAt pode ser anulada, ou nil
// se o prazo já passou. Vale só para a última promoção da pessoa.
func CancelUntil(registeredAt, now time.Time) *time.Time {
	until := registeredAt.Add(cancelPeriod)
	if !now.Before(until) {
		return nil
	}
	return &until
}

// Records devolve, por promoção, os dados que só administradores veem no perfil. lastID é a
// promoção mais recente que vale; só ela pode ser anulada, e nunca pela própria pessoa.
func Records(
	ctx context.Context, q *store.Queries, employeeID, lastID int64, isSelf bool, now time.Time,
) (map[int64]Record, error) {
	rows, err := q.ListPromotionRecords(ctx, employeeID)
	if err != nil {
		return nil, fmt.Errorf("listar registros de promoção: %w", err)
	}
	records := make(map[int64]Record, len(rows))
	for _, row := range rows {
		record := Record{
			PromotionID: row.ID, RegisteredAt: row.CreatedAt.Time,
			OldSalaryCents: int8OrNil(row.OldSalaryCents), NewSalaryCents: int8OrNil(row.NewSalaryCents),
		}
		if row.PromotedBy != "" {
			record.PromotedBy = &row.PromotedBy
		}
		if row.ID == lastID && !isSelf {
			record.CancelUntil = CancelUntil(row.CreatedAt.Time, now)
		}
		records[row.ID] = record
	}
	return records, nil
}

func checkDate(window reviews.Window, date time.Time) error {
	first, last := time.Time(window.MinDate), time.Time(window.MaxDate)
	if !date.Before(first) && !date.After(last) {
		return nil
	}
	const layout = "02/01/2006"
	if first.Equal(last) {
		return httpapi.InvalidField("invalid_date", fmt.Sprintf("A única data possível é %s.", first.Format(layout)))
	}
	return httpapi.InvalidField("invalid_date",
		fmt.Sprintf("Escolha uma data de %s a %s.", first.Format(layout), last.Format(layout)))
}

// constraintError traduz as regras do banco que a tela também confere.
func constraintError(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}
	switch pgErr.ConstraintName {
	case "promotion_is_not_self_promotion":
		return ErrSelf
	case "promotion_does_not_lower_level":
		return httpapi.InvalidField("invalid_position", "A promoção não pode descer de nível.")
	case "promotion_cancellations_pkey":
		return ErrNotCancelable
	}
	return err
}

func audit(
	ctx context.Context, q *store.Queries, action string, viewer accounts.Viewer, id int64, client accounts.Client,
	details auditDetails,
) error {
	encoded, err := json.Marshal(details)
	if err != nil {
		return err
	}
	return q.CreateAuditEntry(ctx, store.CreateAuditEntryParams{
		ActorUserID: pgtype.Int8{Int64: viewer.UserID, Valid: true}, Action: action, Entity: "promotion",
		EntityID: pgtype.Int8{Int64: id, Valid: true}, Ip: client.IP, Details: encoded,
	})
}

// isBlank também considera vazio o texto feito só de caracteres invisíveis, como o espaço de largura
// zero que vem junto ao colar de outro programa.
func isBlank(text string) bool {
	return strings.TrimFunc(text, func(r rune) bool { return unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) }) == ""
}

func (s *Service) today() time.Time {
	return reviews.DateOf(time.Now().In(s.location))
}

func notFoundOr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func textOrNil(text pgtype.Text) *string {
	if !text.Valid {
		return nil
	}
	return &text.String
}

func int8OrNil(value pgtype.Int8) *int64 {
	if !value.Valid {
		return nil
	}
	return &value.Int64
}
