package accounts

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

const (
	minPasswordLength = 12
	// Limite em bytes: evita gastar CPU com senhas gigantes.
	maxPasswordBytes = 256
)

// Parâmetros do Argon2id recomendados pela OWASP: 19 MiB, 2 passadas, 1 thread.
// Ficam gravados junto de cada hash, então podem subir sem invalidar as senhas antigas.
const (
	argonMemory  = 19 * 1024
	argonTime    = 2
	argonThreads = 1
	saltLength   = 16
	keyLength    = 32
)

// hashSlots limita quantos cálculos de hash rodam ao mesmo tempo: cada uma usa 19 MiB, e muitos
// logins simultâneos esgotariam a memória do servidor.
var hashSlots = make(chan struct{}, 8)

var (
	ErrWeakPassword = fmt.Errorf("a senha precisa ter ao menos %d caracteres e no máximo %d bytes",
		minPasswordLength, maxPasswordBytes)
	errInvalidHash = errors.New("hash de senha em formato desconhecido")
)

// deriveKey calcula o Argon2id. Espera uma vaga ou o fim da requisição.
func deriveKey(ctx context.Context, password string, salt []byte, passes, memory uint32, threads uint8) ([]byte, error) {
	select {
	case hashSlots <- struct{}{}:
		defer func() { <-hashSlots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return argon2.IDKey([]byte(password), salt, passes, memory, threads, keyLength), nil
}

// HashPassword valida o tamanho e devolve a senha protegida, no formato padrão do Argon2.
func HashPassword(ctx context.Context, password string) (string, error) {
	if utf8.RuneCountInString(password) < minPasswordLength || len(password) > maxPasswordBytes {
		return "", ErrWeakPassword
	}
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := deriveKey(ctx, password, salt, argonTime, argonMemory, argonThreads)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version,
		argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

// verifyPassword compara em tempo constante.
func verifyPassword(ctx context.Context, password, encoded string) (bool, error) {
	// "", "argon2id", "v=19", "m=..,t=..,p=..", sal, chave
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return false, errInvalidHash
	}
	var memory, passes uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &passes, &threads); err != nil {
		return false, errInvalidHash
	}
	salt, saltErr := base64.RawStdEncoding.DecodeString(parts[4])
	key, keyErr := base64.RawStdEncoding.DecodeString(parts[5])
	if saltErr != nil || keyErr != nil || len(key) != keyLength || passes == 0 || threads == 0 {
		return false, errInvalidHash
	}

	candidate, err := deriveKey(ctx, password, salt, passes, memory, threads)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(candidate, key) == 1, nil
}
