package reviews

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

// content são os dados do formulário, já conferidos. Falta só comparar a data com o período
// aceito, que depende da pessoa.
type content struct {
	date                                time.Time
	score                               int16
	deliveries, strengths, improvements string
}

// create registra um feedback. As permissões são conferidas aqui, e não só ao abrir a tela: a
// pessoa pode ter mudado de time ou sido desativada com o formulário aberto.
func (s *Service) create(
	ctx context.Context, viewer accounts.Viewer, employeeID int64, body reviewRequest, client accounts.Client,
) (saved savedResponse, err error) {
	data, err := parse(body)
	if err != nil {
		return savedResponse{}, err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		subject, _, err := lockSubject(ctx, q, viewer, employeeID)
		if err != nil {
			return err
		}
		if err := CheckReviewer(viewer, subject); err != nil {
			return err
		}
		if subject.LastReview != nil && data.date.Equal(*subject.LastReview) {
			return ErrDateTaken
		}
		today := s.today()
		window := NewReviewWindow(viewer, subject, today)
		if window == nil {
			return ErrNoDateLeft
		}
		if err := checkDate(*window, data.date); err != nil {
			return err
		}
		saved.ID, err = q.CreateReview(ctx, store.CreateReviewParams{
			EmployeeID: employeeID, ReviewerUserID: viewer.UserID, ReviewDate: pgDate(data.date), Score: data.score,
			Deliveries: data.deliveries, Strengths: data.strengths, Improvements: data.improvements,
		})
		if err != nil {
			return err
		}
		saved.NextFeedback = NextFeedbackFor(subject.HireDate, &data.date, today)
		return audit(ctx, q, "review.created", viewer, saved.ID, client, auditDetails{EmployeeID: employeeID})
	})
	if err != nil {
		return savedResponse{}, fmt.Errorf("registrar feedback: %w", constraintError(err))
	}
	return saved, nil
}

// update corrige o último feedback da pessoa. Só quem o registrou pode, dentro de editPeriod.
func (s *Service) update(
	ctx context.Context, viewer accounts.Viewer, id int64, body reviewRequest, client accounts.Client,
) (saved savedResponse, err error) {
	data, err := parse(body)
	if err != nil {
		return savedResponse{}, err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		employeeID, err := q.GetReviewedEmployeeID(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		subject, rows, err := lockSubject(ctx, q, viewer, employeeID)
		if err != nil {
			return err
		}
		now := time.Now().In(s.location)
		window := EditWindow(viewer, subject, rows, now)
		if window == nil || rows[0].ID != id {
			return ErrLocked
		}
		if err := checkDate(*window, data.date); err != nil {
			return err
		}
		saved = savedResponse{ID: id, NextFeedback: NextFeedbackFor(subject.HireDate, &data.date, DateOf(now))}
		fields := changedFields(rows[0], data)
		if len(fields) == 0 {
			return nil
		}
		err = q.UpdateReview(ctx, store.UpdateReviewParams{
			ID: id, ReviewDate: pgDate(data.date), Score: data.score,
			Deliveries: data.deliveries, Strengths: data.strengths, Improvements: data.improvements,
		})
		if err != nil {
			return err
		}
		return audit(ctx, q, "review.updated", viewer, id, client, auditDetails{EmployeeID: employeeID, Fields: fields})
	})
	if err != nil {
		return savedResponse{}, fmt.Errorf("corrigir feedback: %w", constraintError(err))
	}
	return saved, nil
}

// lockSubject trava o cadastro da pessoa, para dois feedbacks simultâneos não passarem pela
// mesma conferência de datas, e devolve os feedbacks dela, do mais recente para o mais antigo.
func lockSubject(
	ctx context.Context, q *store.Queries, viewer accounts.Viewer, employeeID int64,
) (Subject, []store.ListEmployeeReviewsRow, error) {
	if _, err := q.LockEmployee(ctx, employeeID); err != nil {
		return Subject{}, nil, notFoundOr(err)
	}
	row, err := q.GetReviewSubject(ctx, store.GetReviewSubjectParams{
		ID: employeeID, IsAdmin: viewer.IsAdmin, ViewerEmployeeID: viewer.EmployeeID,
	})
	if err != nil {
		return Subject{}, nil, notFoundOr(err)
	}
	rows, err := q.ListEmployeeReviews(ctx, employeeID)
	if err != nil {
		return Subject{}, nil, err
	}
	return Subject{
		EmployeeID: row.ID, IsActive: row.IsActive, LeaderID: row.LeaderID.Int64,
		HireDate: row.HireDate.Time, LastReview: LastDate(rows),
	}, rows, nil
}

func notFoundOr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func parse(body reviewRequest) (content, error) {
	date, err := httpapi.ParseDate(body.Date, "invalid_date", "Informe a data da conversa.")
	if err != nil {
		return content{}, err
	}
	if body.Score < 1 || body.Score > 5 {
		return content{}, httpapi.InvalidField("invalid_score", "Escolha uma nota de 1 a 5.")
	}
	data := content{
		date: date, score: body.Score,
		deliveries: CleanText(body.Deliveries), strengths: optionalText(body.Strengths),
		improvements: optionalText(body.Improvements),
	}
	if IsBlank(data.deliveries) {
		data.deliveries = ""
	}
	if data.deliveries == "" {
		return content{}, httpapi.InvalidField("invalid_deliveries", "Descreva ao menos uma entrega.")
	}
	for _, field := range []struct{ code, text string }{
		{"invalid_deliveries", data.deliveries},
		{"invalid_strengths", data.strengths},
		{"invalid_improvements", data.improvements},
	} {
		if utf8.RuneCountInString(field.text) > maxTextRunes {
			return content{}, httpapi.InvalidField(field.code, "Use até 4.000 caracteres.")
		}
	}
	return data, nil
}

// IsBlank também considera vazio o texto feito só de caracteres invisíveis, como o espaço de largura
// zero que vem junto ao colar de outro programa.
func IsBlank(text string) bool {
	return strings.TrimFunc(text, func(r rune) bool { return unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) }) == ""
}

// optionalText limpa um campo opcional e o deixa vazio quando só há caracteres invisíveis.
func optionalText(text string) string {
	if text = CleanText(text); IsBlank(text) {
		return ""
	}
	return text
}

// CleanText mantém as quebras de linha e tira os caracteres invisíveis que vêm junto ao colar
// de outro programa.
func CleanText(text string) string {
	text = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\v", "\n").Replace(text)
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, text))
}

func checkDate(window Window, date time.Time) error {
	if window.contains(date) {
		return nil
	}
	const layout = "02/01/2006"
	first, last := time.Time(window.MinDate).Format(layout), time.Time(window.MaxDate).Format(layout)
	if first == last {
		return httpapi.InvalidField("invalid_date", fmt.Sprintf("A única data disponível é %s.", first))
	}
	return httpapi.InvalidField("invalid_date", fmt.Sprintf("Escolha uma data de %s a %s.", first, last))
}

func changedFields(old store.ListEmployeeReviewsRow, data content) []string {
	var fields []string
	for _, field := range []struct {
		name    string
		changed bool
	}{
		{"date", !old.ReviewDate.Time.Equal(data.date)},
		{"score", old.Score != data.score},
		{"deliveries", old.Deliveries != data.deliveries},
		{"strengths", old.Strengths != data.strengths},
		{"improvements", old.Improvements != data.improvements},
	} {
		if field.changed {
			fields = append(fields, field.name)
		}
	}
	return fields
}

// constraintError traduz as restrições do banco que a pessoa pode resolver.
func constraintError(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}
	switch pgErr.ConstraintName {
	case "performance_reviews_one_per_day":
		return ErrDateTaken
	case "review_is_not_self_review":
		return ErrSelfReview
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
		ActorUserID: pgtype.Int8{Int64: viewer.UserID, Valid: true}, Action: action, Entity: "review",
		EntityID: pgtype.Int8{Int64: id, Valid: true}, Ip: client.IP, Details: encoded,
	})
}

func (s *Service) today() time.Time {
	return DateOf(time.Now().In(s.location))
}

func pgDate(date time.Time) pgtype.Date {
	return pgtype.Date{Time: date, Valid: true}
}
