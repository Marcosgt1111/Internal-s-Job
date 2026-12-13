package accounts

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"testing"
)

func TestPasswordHash(t *testing.T) {
	ctx := context.Background()
	password := "ção " + rand.Text()
	first, err := HashPassword(ctx, password)
	if err != nil {
		t.Fatal(err)
	}
	second, err := HashPassword(ctx, password)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("a mesma senha deveria gerar hashes diferentes (sal)")
	}
	if !strings.HasPrefix(first, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("formato inesperado: %s", first)
	}
	if ok, err := verifyPassword(ctx, password, first); err != nil || !ok {
		t.Fatalf("senha certa recusada: %v", err)
	}
	if ok, err := verifyPassword(ctx, password+"x", first); err != nil || ok {
		t.Fatalf("senha errada aceita: %v", err)
	}
}

func TestPasswordLength(t *testing.T) {
	ctx := context.Background()
	for _, password := range []string{"", "curta", strings.Repeat("a", maxPasswordBytes+1)} {
		if _, err := HashPassword(ctx, password); !errors.Is(err, ErrWeakPassword) {
			t.Fatalf("senha de %d bytes: erro = %v", len(password), err)
		}
	}
}

func TestVerifyRejectsUnknownHash(t *testing.T) {
	for _, hash := range []string{"", "texto", "$2a$10$abc", "$argon2id$v=19$m=19456,t=2,p=1$semchave"} {
		if ok, err := verifyPassword(context.Background(), "qualquer senha", hash); ok || err == nil {
			t.Fatalf("hash %q deveria falhar", hash)
		}
	}
}
