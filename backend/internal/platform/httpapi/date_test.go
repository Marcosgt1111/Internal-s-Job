package httpapi

import (
	"errors"
	"testing"
)

func TestParseDateTellsMissingFromInvalid(t *testing.T) {
	if _, err := ParseDate("2026-12-24", "invalid_date", "Informe a data."); err != nil {
		t.Fatalf("data válida recusada: %v", err)
	}
	for text, want := range map[string]string{
		"":           "Informe a data.",
		"  ":         "Informe a data.",
		"2026-02-30": "Data inválida. Confira o dia, o mês e o ano.",
		"24/12/2026": "Data inválida. Confira o dia, o mês e o ano.",
	} {
		_, err := ParseDate(text, "invalid_date", "Informe a data.")
		var field *FieldError
		if !errors.As(err, &field) || field.Message != want || field.Code != "invalid_date" {
			t.Errorf("%q: %v", text, err)
		}
	}
}
