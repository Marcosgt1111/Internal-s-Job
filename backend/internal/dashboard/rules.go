package dashboard

import (
	"time"

	"internaljobsite/internal/reviews"
	"internaljobsite/internal/store"
)

// Critério de "Prontos para subir", sempre contado no nível atual.
const (
	readyMinAverage = 4.5
	readyMinReviews = 2
	readyMinMonths  = 12
)

// maxUpcoming é quantas pessoas cabem em "Próximos feedbacks".
const maxUpcoming = 5

// nextLevel devolve o nível seguinte, ou false para quem já está no último.
func nextLevel(level store.PositionLevel) (store.PositionLevel, bool) {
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

// isReady aplica o critério. average é a média sem arredondar: 4,46 aparece como 4,5, mas não basta.
func isReady(levelSince time.Time, reviewCount int64, average float64, today time.Time) bool {
	return reviewCount >= readyMinReviews && average >= readyMinAverage &&
		!reviews.AddMonths(levelSince, readyMinMonths).After(today)
}
