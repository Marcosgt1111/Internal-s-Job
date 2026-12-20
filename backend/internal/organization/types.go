// Package organization cuida da estrutura da empresa: departamentos, times, líderes e cargos.
package organization

import (
	"errors"
	"time"

	"internaljobsite/internal/store"
)

var (
	ErrNotFound      = errors.New("item inexistente")
	ErrStale         = errors.New("o item mudou depois de aberto")
	ErrNameTaken     = errors.New("nome já usado")
	ErrPositionTaken = errors.New("o cargo já tem este nível")
	ErrUnknownOption = errors.New("departamento ou líder inexistente")

	ErrDepartmentInUse = errors.New("o departamento tem times")
	ErrTeamInUse       = errors.New("o time tem pessoas")
	ErrPositionInUse   = errors.New("o cargo já foi usado")
)

type response struct {
	People            int64        `json:"people"`            // contas ativas, com ou sem time
	PeopleWithoutTeam int64        `json:"peopleWithoutTeam"` // já incluídas em people
	Departments       []department `json:"departments"`       // do maior para o menor
	Positions         []position   `json:"positions"`
}

type department struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	People int64  `json:"people"`
	Teams  []team `json:"teams"`
	// UpdatedAt só vai para administradores. Volta na edição, para perceber mudanças de outra pessoa.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

type team struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	People  int64  `json:"people"`
	LedByMe bool   `json:"ledByMe"`
	// Admin só existe na resposta para administradores: líderes não recebem nem o campo.
	Admin *adminTeam `json:"admin,omitempty"`
}

type adminTeam struct {
	Leader    *leader   `json:"leader"` // nil: a administração avalia o time
	UpdatedAt time.Time `json:"updatedAt"`
}

type leader struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type position struct {
	Title  string          `json:"title"`
	Levels []positionLevel `json:"levels"` // só os níveis cadastrados, na ordem da carreira
}

type positionLevel struct {
	Level  store.PositionLevel `json:"level"`
	People int64               `json:"people"`
	// Admin só existe na resposta para administradores: é onde está o salário.
	Admin *adminPosition `json:"admin,omitempty"`
}

type adminPosition struct {
	ID              int64     `json:"id"`
	BaseSalaryCents int64     `json:"baseSalaryCents"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type createdResponse struct {
	ID int64 `json:"id"`
}

type newDepartmentRequest struct {
	Name string `json:"name"`
}

type departmentRequest struct {
	Name      string    `json:"name"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type newTeamRequest struct {
	Name         string `json:"name"`
	DepartmentID int64  `json:"departmentId"`
	LeaderID     *int64 `json:"leaderId"` // null: sem líder
}

type teamRequest struct {
	newTeamRequest
	UpdatedAt time.Time `json:"updatedAt"`
}

type newPositionRequest struct {
	Title           string              `json:"title"`
	Level           store.PositionLevel `json:"level"`
	BaseSalaryCents int64               `json:"baseSalaryCents"`
}

type salaryRequest struct {
	BaseSalaryCents int64     `json:"baseSalaryCents"`
	UpdatedAt       time.Time `json:"updatedAt"`
}
