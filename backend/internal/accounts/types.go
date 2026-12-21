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

	// Prazo dos links de senha. O convite dura mais: quem recebe ainda não usa o sistema.
	inviteMaxAge = 3 * 24 * time.Hour
	resetMaxAge  = 24 * time.Hour
)

var (
	// ErrInvalidCredentials não diz se o erro foi no e-mail, na senha ou numa conta desativada.
	ErrInvalidCredentials = errors.New("e-mail ou senha incorretos")
	ErrTooManyAttempts    = errors.New("muitas tentativas de login")
	ErrNoSession          = errors.New("sessão inexistente ou vencida")
	ErrAdminHasPassword   = errors.New("este usuário já tem senha")

	// ErrInvalidLink não diz se o link nunca existiu, venceu, já foi usado ou foi trocado.
	ErrInvalidLink     = errors.New("link de senha inválido")
	ErrOwnAccount      = errors.New("o administrador não faz isso com a própria conta")
	ErrAccountNotFound = errors.New("conta inexistente")
	ErrInactiveAccount = errors.New("conta desativada")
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

func (a Account) IsAdmin() bool {
	return a.Role == store.UserRoleAdmin
}

// Viewer é quem está consultando. O valor zero não enxerga ninguém.
type Viewer struct {
	UserID     int64
	IsAdmin    bool
	EmployeeID int64 // zero: sem cadastro de colaborador
}

func (a Account) Viewer() Viewer {
	viewer := Viewer{UserID: a.UserID, IsAdmin: a.IsAdmin()}
	if a.EmployeeID != nil {
		viewer.EmployeeID = *a.EmployeeID
	}
	return viewer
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

// PasswordLink traz o token em texto uma única vez: o banco só guarda o hash.
// URL é o link pronto, montado pelo servidor com APP_PUBLIC_URL (nunca com o endereço do pedido).
type PasswordLink struct {
	Token     string    `json:"token"`
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type accountResponse struct {
	ID            int64          `json:"id"`
	Name          string         `json:"name"`
	Email         string         `json:"email"`
	Role          store.UserRole `json:"role"`
	IsActive      bool           `json:"isActive"`
	HasPassword   bool           `json:"hasPassword"`
	LinkExpiresAt *time.Time     `json:"linkExpiresAt"` // nil: sem link pendente
	LeadsTeams    []string       `json:"leadsTeams"`    // ficam sem líder se a conta for desativada
}

type checkLinkRequest struct {
	Token string `json:"token"`
}

type checkLinkResponse struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	IsInvite bool   `json:"isInvite"`
}

type setPasswordRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

// Prazos usados pela limpeza diária (internal/maintenance), que apaga o que já venceu.
const (
	SessionMaxIdle = sessionMaxIdle
	AttemptWindow  = attemptWindow
)
