package reviews

import "errors"

// maxTextRunes vale para cada texto do feedback.
const maxTextRunes = 4000

var (
	// ErrNotFound também vale para quem existe, mas está fora do alcance de quem pergunta.
	ErrNotFound   = errors.New("pessoa ou feedback inexistente ou fora do alcance")
	ErrDateTaken  = errors.New("já existe feedback nesta data")
	ErrNoDateLeft = errors.New("nenhuma data disponível para um novo feedback")
)

type reviewRequest struct {
	Date         string `json:"date"`
	Score        int16  `json:"score"`
	Deliveries   string `json:"deliveries"`
	Strengths    string `json:"strengths"`
	Improvements string `json:"improvements"`
}

type savedResponse struct {
	ID           int64        `json:"id"`
	NextFeedback NextFeedback `json:"nextFeedback"`
}

// auditDetails vai para a auditoria, que a aplicação não apaga: nada de nota nem de textos.
type auditDetails struct {
	EmployeeID int64    `json:"employeeId"`
	Fields     []string `json:"fields,omitempty"` // campos alterados na correção
}
