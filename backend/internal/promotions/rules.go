// Package promotions registra e anula promoções, e reúne as regras de quem está pronto para subir.
package promotions

import (
	"errors"
	"math"
	"time"

	"internaljobsite/internal/platform/httpapi"
	"internaljobsite/internal/reviews"
	"internaljobsite/internal/store"
)

// ReadyRule é o critério de "Prontos para subir", sempre contado no nível atual. Vai nas respostas
// para a tela explicar o critério sem repetir os números.
type ReadyRule struct {
	MinAverage float64 `json:"minAverage"`
	MinReviews int     `json:"minReviews"`
	MinMonths  int     `json:"minMonths"`
}

var Rule = ReadyRule{MinAverage: 4.5, MinReviews: 2, MinMonths: 12}

const (
	// backdateDays é até quantos dias atrás a vigência pode ir.
	backdateDays = 30
	// cancelPeriod é o prazo para anular uma promoção registrada por engano.
	cancelPeriod = 30 * 24 * time.Hour
	// trendSize é quantos feedbacks, do nível atual, entram na tendência.
	trendSize = 5
	// trendStep é a diferença que já conta como subida ou queda.
	trendStep = 0.5

	maxJustificationRunes = 4000
	maxReasonRunes        = 1000
)

var (
	ErrNotFound      = errors.New("colaborador não encontrado")
	ErrSelf          = errors.New("ninguém promove a si mesmo")
	ErrInactive      = errors.New("a conta da pessoa está desativada")
	ErrStale         = errors.New("o cargo ou a remuneração mudou")
	ErrNoDate        = errors.New("ainda não há data possível")
	ErrPromotionGone = errors.New("promoção não encontrada")
	ErrNotCancelable = errors.New("a promoção não pode mais ser anulada")
)

// Missing devolve o que falta para a pessoa estar pronta para subir. average é a média sem
// arredondar: 4,46 aparece como 4,5, mas não basta.
func Missing(level store.PositionLevel, since time.Time, count int64, average float64, today time.Time) []string {
	missing := []string{}
	if _, ok := NextLevel(level); !ok {
		missing = append(missing, "last_level")
	}
	if count == 0 || average < Rule.MinAverage {
		missing = append(missing, "average")
	}
	if count < int64(Rule.MinReviews) {
		missing = append(missing, "reviews")
	}
	if reviews.AddMonths(since, Rule.MinMonths).After(today) {
		missing = append(missing, "months")
	}
	return missing
}

// NextLevel devolve o nível seguinte, ou false para quem já está no último.
func NextLevel(level store.PositionLevel) (store.PositionLevel, bool) {
	switch level {
	case store.PositionLevelJunior:
		return store.PositionLevelPleno, true
	case store.PositionLevelPleno:
		return store.PositionLevelSenior, true
	case store.PositionLevelSenior:
		return store.PositionLevelSpecialist, true
	default:
		return "", false
	}
}

func levelRank(level store.PositionLevel) int {
	switch level {
	case store.PositionLevelJunior:
		return 0
	case store.PositionLevelPleno:
		return 1
	case store.PositionLevelSenior:
		return 2
	default:
		return 3
	}
}

// Kind diz que mudança a promoção faz. Descer de nível ou reduzir a remuneração não é aceito.
type Kind string

const (
	KindNext    Kind = "next"    // o nível seguinte, no mesmo cargo ou em outro
	KindSkip    Kind = "skip"    // pula um nível ou mais
	KindLateral Kind = "lateral" // outro cargo no mesmo nível
)

type positionFacts struct {
	id          int64
	level       store.PositionLevel
	salaryCents int64
}

// kindOf classifica a mudança, ou devolve false quando ela não é aceita.
func kindOf(current, proposed positionFacts) (Kind, bool) {
	if proposed.id == current.id || proposed.salaryCents < current.salaryCents {
		return "", false
	}
	switch diff := levelRank(proposed.level) - levelRank(current.level); {
	case diff < 0:
		return "", false
	case diff == 0:
		return KindLateral, true
	case diff == 1:
		return KindNext, true
	default:
		return KindSkip, true
	}
}

// dateWindow são as datas de vigência aceitas: de backdateDays atrás até hoje, depois da admissão e
// da última promoção. nil quando não há nenhuma.
func dateWindow(hireDate time.Time, lastPromotion *time.Time, today time.Time) *reviews.Window {
	first := today.AddDate(0, 0, -backdateDays)
	if !hireDate.Before(first) {
		first = hireDate.AddDate(0, 0, 1)
	}
	if lastPromotion != nil && !lastPromotion.Before(first) {
		first = lastPromotion.AddDate(0, 0, 1)
	}
	if first.After(today) {
		return nil
	}
	return &reviews.Window{MinDate: httpapi.Date(first), MaxDate: httpapi.Date(today)}
}

// Trend compara a última nota do nível atual com a média das anteriores.
type Trend struct {
	Kind            string   `json:"kind"` // up, down, stable, few (um feedback) ou none
	Last            *int16   `json:"last"`
	PreviousAverage *float64 `json:"previousAverage"`
}

// trendOf recebe as notas do nível atual, da mais recente para a mais antiga.
func trendOf(scores []int16) Trend {
	switch len(scores) {
	case 0:
		return Trend{Kind: "none"}
	case 1:
		return Trend{Kind: "few", Last: &scores[0]}
	}
	scores = scores[:min(len(scores), trendSize)]
	var sum float64
	for _, score := range scores[1:] {
		sum += float64(score)
	}
	previous := sum / float64(len(scores)-1)
	trend := Trend{Kind: "stable", Last: &scores[0], PreviousAverage: round(previous, 1)}
	switch diff := float64(scores[0]) - previous; {
	case diff >= trendStep:
		trend.Kind = "up"
	case diff <= -trendStep:
		trend.Kind = "down"
	}
	return trend
}

// lateGaps conta os intervalos entre feedbacks registrados que passaram do ciclo de 6 meses. O
// tempo entre a admissão e o primeiro não conta: pode ser anterior ao sistema. dates vem do mais
// recente para o mais antigo.
func lateGaps(dates []time.Time) int {
	late := 0
	for i := 0; i+1 < len(dates); i++ {
		if dates[i].After(reviews.AddMonths(dates[i+1], reviews.IntervalMonths)) {
			late++
		}
	}
	return late
}

func round(value float64, places int) *float64 {
	factor := math.Pow(10, float64(places))
	rounded := math.Round(value*factor) / factor
	return &rounded
}
