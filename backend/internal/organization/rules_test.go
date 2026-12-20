package organization

import (
	"strings"
	"testing"

	"internaljobsite/internal/store"
)

func TestCleanName(t *testing.T) {
	for input, want := range map[string]string{
		"  Gestão   de \t Pessoas ": "Gestão de Pessoas",
		strings.Repeat("é", 80):     strings.Repeat("é", 80),
		"P&D / Ação (nº 1) 🚀":       "P&D / Ação (nº 1) 🚀",
		"Gesta\u0303o":              "Gesta\u0303o",
	} {
		if got, err := cleanName(input); err != nil || got != want {
			t.Errorf("cleanName(%q) = %q, %v", input, got, err)
		}
	}
	for _, input := range []string{"", " \n ", strings.Repeat("é", 81), "nulo\x00",
		"Ven\u200bdas", "\u200b", "Vendas\ufeff", "Ven\u00addas", "\u202esadneV", "Vendas\u2066", "\u3164", "\u2800", "Vendas\ufe0f"} {
		if _, err := cleanName(input); err == nil {
			t.Errorf("cleanName(%q) deveria recusar", input)
		}
	}
}

func TestCheckSalary(t *testing.T) {
	for cents, valid := range map[int64]bool{-1: false, 0: false, 1: true, maxSalaryCents: true, maxSalaryCents + 1: false} {
		if got := checkSalary(cents) == nil; got != valid {
			t.Errorf("checkSalary(%d) válido = %v", cents, got)
		}
	}
}

func TestCheckLevel(t *testing.T) {
	if checkLevel(store.PositionLevelSpecialist) != nil || checkLevel("") == nil || checkLevel("estagio") == nil {
		t.Error("níveis aceitos diferentes do esperado")
	}
}
