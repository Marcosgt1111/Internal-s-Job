// Package employees cuida do cadastro, da lista e do perfil dos colaboradores.
package employees

import (
	"errors"
	"time"

	"internaljobsite/internal/platform/httpapi"
	"internaljobsite/internal/reviews"
	"internaljobsite/internal/store"
)

const (
	maxTextRunes  = 120
	maxEmailBytes = 254
	// Admissões futuras são aceitas até este prazo: dá para cadastrar quem ainda vai começar.
	maxHireAhead = 365 * 24 * time.Hour
)

var oldestHireDate = time.Date(1950, 1, 1, 0, 0, 0, 0, time.UTC)

var (
	// ErrNotFound também vale para quem existe, mas está fora do alcance de quem pergunta.
	ErrNotFound       = errors.New("colaborador inexistente ou fora do alcance")
	ErrEmailTaken     = errors.New("e-mail já usado por outra conta")
	ErrPositionLocked = errors.New("o cargo só muda por promoção")
	ErrUnknownOption  = errors.New("time ou cargo inexistente")
)

// FieldError aponta o campo inválido do formulário. Code identifica o campo no frontend.
type FieldError struct {
	Code, Message string
}

func (e *FieldError) Error() string { return e.Message }

// Viewer é quem está consultando. O valor zero não enxerga ninguém.
type Viewer struct {
	IsAdmin    bool
	EmployeeID int64 // zero: sem cadastro de colaborador
}

type employeeRequest struct {
	Name           string `json:"name"`
	Email          string `json:"email"`
	HireDate       string `json:"hireDate"`
	TeamID         *int64 `json:"teamId"` // null: sem time
	PositionID     int64  `json:"positionId"`
	StudyArea      string `json:"studyArea"`
	Specialization string `json:"specialization"`
}

type createdResponse struct {
	ID int64 `json:"id"`
}

type nextFeedback struct {
	DueDate      httpapi.Date   `json:"dueDate"`
	Status       reviews.Status `json:"status"`
	DaysUntilDue int            `json:"daysUntilDue"`
}

type employeeSummary struct {
	ID           int64               `json:"id"`
	Name         string              `json:"name"`
	Title        string              `json:"title"`
	Level        store.PositionLevel `json:"level"`
	Team         *string             `json:"team"`
	StudyArea    string              `json:"studyArea"`
	HireDate     httpapi.Date        `json:"hireDate"`
	IsActive     bool                `json:"isActive"`
	AverageScore *float64            `json:"averageScore"` // nil: sem feedback
	NextFeedback nextFeedback        `json:"nextFeedback"`
}

type review struct {
	ID           int64        `json:"id"`
	Date         httpapi.Date `json:"date"`
	Score        int16        `json:"score"`
	Reviewer     string       `json:"reviewer"`
	Deliveries   string       `json:"deliveries"`
	Strengths    string       `json:"strengths"`
	Improvements string       `json:"improvements"`
}

// careerStep é um cargo que a pessoa teve. A justificativa é a da promoção que levou a ele.
type careerStep struct {
	Title         string              `json:"title"`
	Level         store.PositionLevel `json:"level"`
	Since         httpapi.Date        `json:"since"`
	Until         *httpapi.Date       `json:"until"` // nil: cargo atual
	Justification string              `json:"justification"`
}

type profile struct {
	ID             int64               `json:"id"`
	Name           string              `json:"name"`
	Title          string              `json:"title"`
	Level          store.PositionLevel `json:"level"`
	Team           *string             `json:"team"`
	Department     *string             `json:"department"`
	Leader         *string             `json:"leader"` // nil: time sem líder, ou a própria pessoa lidera
	HireDate       httpapi.Date        `json:"hireDate"`
	StudyArea      string              `json:"studyArea"`
	Specialization string              `json:"specialization"`
	IsActive       bool                `json:"isActive"`
	NextFeedback   nextFeedback        `json:"nextFeedback"`
	Reviews        []review            `json:"reviews"`
	Career         []careerStep        `json:"career"`
	// Admin só existe na resposta para administradores: líderes não recebem nem o campo.
	Admin *adminProfile `json:"admin,omitempty"`
}

type adminProfile struct {
	UserID            int64    `json:"userId"`
	Email             string   `json:"email"`
	HasPassword       bool     `json:"hasPassword"`
	BaseSalaryCents   int64    `json:"baseSalaryCents"`
	TeamID            *int64   `json:"teamId"`
	PositionID        int64    `json:"positionId"`
	CanChangePosition bool     `json:"canChangePosition"`
	LeadsTeams        []idName `json:"leadsTeams"`
}

type idName struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type teamOption struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Department string `json:"department"`
}

type positionOption struct {
	ID    int64               `json:"id"`
	Title string              `json:"title"`
	Level store.PositionLevel `json:"level"`
}

type optionsResponse struct {
	Teams     []teamOption     `json:"teams"`
	Positions []positionOption `json:"positions"`
}
