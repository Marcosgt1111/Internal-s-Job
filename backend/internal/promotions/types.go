package promotions

import (
	"time"

	"internaljobsite/internal/platform/httpapi"
	"internaljobsite/internal/reviews"
	"internaljobsite/internal/store"
)

// evaluation é a tela "Avaliar promoção". Só vai para administradores: traz remunerações.
type evaluation struct {
	Employee   person          `json:"employee"`
	Current    current         `json:"current"`
	Options    []option        `json:"options"`    // só as mudanças aceitas
	DateWindow *reviews.Window `json:"dateWindow"` // nil: ainda não há data possível
	Evidence   evidence        `json:"evidence"`
}

type person struct {
	ID         int64        `json:"id"`
	Name       string       `json:"name"`
	Team       *string      `json:"team"`
	Department *string      `json:"department"`
	HireDate   httpapi.Date `json:"hireDate"`
}

type positionView struct {
	ID              int64               `json:"id"`
	Title           string              `json:"title"`
	Level           store.PositionLevel `json:"level"`
	BaseSalaryCents int64               `json:"baseSalaryCents"`
	// UpdatedAt volta no registro: se a remuneração mudar com a tela aberta, o registro é recusado.
	UpdatedAt time.Time `json:"updatedAt"`
}

type current struct {
	positionView
	Since      httpapi.Date `json:"since"`      // desde quando está neste cargo
	LevelSince httpapi.Date `json:"levelSince"` // desde quando está neste nível
}

type option struct {
	positionView
	Kind Kind `json:"kind"`
}

type evidence struct {
	ReviewCount     int                  `json:"reviewCount"`  // no nível atual
	AverageScore    *float64             `json:"averageScore"` // no nível atual, com duas casas; nil: sem feedback
	Trend           Trend                `json:"trend"`
	RecordedReviews int                  `json:"recordedReviews"` // todos, para "Feedbacks em dia"
	LateGaps        int                  `json:"lateGaps"`
	NextFeedback    reviews.NextFeedback `json:"nextFeedback"`
	Missing         []string             `json:"missing"` // o que falta para estar pronta para subir
	ReadyRule       ReadyRule            `json:"readyRule"`
}

type promotionRequest struct {
	PositionID    int64  `json:"positionId"`
	EffectiveDate string `json:"effectiveDate"`
	Justification string `json:"justification"`
	// O que estava na tela: se mudou, o registro é recusado com stale.
	CurrentPositionID int64     `json:"currentPositionId"`
	CurrentUpdatedAt  time.Time `json:"currentUpdatedAt"`
	ProposedUpdatedAt time.Time `json:"proposedUpdatedAt"`
}

type cancelRequest struct {
	Reason string `json:"reason"`
}

type createdResponse struct {
	ID int64 `json:"id"`
}

// auditDetails vai para a auditoria: só ids, nunca salário nem justificativa.
type auditDetails struct {
	EmployeeID     int64  `json:"employeeId"`
	FromPositionID int64  `json:"fromPositionId"`
	ToPositionID   int64  `json:"toPositionId"`
	Kind           Kind   `json:"kind,omitempty"`
	PromotionID    *int64 `json:"promotionId,omitempty"`
}

// Record são os dados de uma promoção que só administradores veem, na trajetória do perfil.
type Record struct {
	PromotionID    int64     `json:"promotionId"`
	PromotedBy     *string   `json:"promotedBy"`     // nil: registrada antes de o sistema guardar
	OldSalaryCents *int64    `json:"oldSalaryCents"` // nil: idem
	NewSalaryCents *int64    `json:"newSalaryCents"`
	RegisteredAt   time.Time `json:"registeredAt"`
	// CancelUntil diz até quando a promoção pode ser anulada; nil: não pode.
	CancelUntil *time.Time `json:"cancelUntil"`
}
