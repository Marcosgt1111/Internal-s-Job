// Package accounts cuida do login, das sessões e de quem está usando o sistema.
package accounts

import (
	"errors"
	"net/netip"
	"time"

	"internaljobsite/internal/store"
)

const (
	// A sessão dura no máximo 8 horas e termina após 30 minutos sem uso.
	sessionMaxAge  = 8 * time.Hour
	sessionMaxIdle = 30 * time.Minute

	// Tentativas sem sucesso aceitas dentro da janela. O limite mais curto vale para a mesma
	// conta no mesmo endereço; os outros freiam ataques espalhados.
	attemptWindow     = 15 * time.Minute
	maxByAccountAndIP = 5
	maxByAccount      = 20
	maxByIP           = 50

	maxUserAgentBytes = 300
)

var (
	// ErrInvalidCredentials não diz se o erro foi no e-mail, na senha ou numa conta desativada.
	ErrInvalidCredentials = errors.New("e-mail ou senha incorretos")
	ErrTooManyAttempts    = errors.New("muitas tentativas de login")
	ErrNoSession          = errors.New("sessão inexistente ou vencida")
	ErrAdminHasPassword   = errors.New("este usuário já tem senha")
)

// Client identifica de onde vem a requisição, para auditoria e limite de tentativas.
type Client struct {
	IP        *netip.Addr
	UserAgent string
}

// Account é a pessoa dona da sessão atual.
type Account struct {
	UserID     int64
	EmployeeID *int64 // nil: administrador sem cadastro de colaborador
	Name       string
	Email      string
	Role       store.UserRole
	IsLeader   bool
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type sessionResponse struct {
	Name       string         `json:"name"`
	Email      string         `json:"email"`
	Role       store.UserRole `json:"role"`
	IsLeader   bool           `json:"isLeader"`
	EmployeeID *int64         `json:"employeeId"`
}
