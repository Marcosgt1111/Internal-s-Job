// Package dashboard resume, no Painel, a situação das pessoas que cada gestor pode ver.
package dashboard

import (
	"internaljobsite/internal/platform/httpapi"
	"internaljobsite/internal/reviews"
	"internaljobsite/internal/store"
)

type response struct {
	Today       httpapi.Date                `json:"today"`
	Totals      totals                      `json:"totals"`
	Departments int                         `json:"departments"` // departamentos com alguém nos totais
	TeamsLed    int                         `json:"teamsLed"`    // times que quem consulta lidera
	Levels      map[store.PositionLevel]int `json:"levels"`      // só os níveis com alguém
	Upcoming    []upcoming                  `json:"upcoming"`
	Ready       []ready                     `json:"ready"`
	ReadyRule   readyRule                   `json:"readyRule"`
}

type totals struct {
	Overdue int `json:"overdue"`
	DueSoon int `json:"dueSoon"`
	OK      int `json:"ok"`
	Active  int `json:"active"`
}

type upcoming struct {
	ID           int64                `json:"id"`
	Name         string               `json:"name"`
	Title        string               `json:"title"`
	Level        store.PositionLevel  `json:"level"`
	Team         *string              `json:"team"`
	Leader       *string              `json:"leader"`    // nil: quem avalia é a administração
	CanReview    bool                 `json:"canReview"` // quem consulta pode registrar um feedback agora
	NextFeedback reviews.NextFeedback `json:"nextFeedback"`
}

type ready struct {
	ID           int64               `json:"id"`
	Name         string              `json:"name"`
	Team         *string             `json:"team"`
	Level        store.PositionLevel `json:"level"`
	NextLevel    store.PositionLevel `json:"nextLevel"`
	AverageScore float64             `json:"averageScore"` // só dos feedbacks no nível atual
}

// readyRule vai na resposta para a tela explicar o critério sem repetir os números.
type readyRule struct {
	MinAverage float64 `json:"minAverage"`
	MinReviews int     `json:"minReviews"`
	MinMonths  int     `json:"minMonths"`
}
