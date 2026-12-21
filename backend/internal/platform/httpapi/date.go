package httpapi

import (
	"strings"
	"time"
)

// Date é uma data sem horário. No JSON aparece como "2026-12-24", sem fuso para confundir.
type Date time.Time

func (d Date) MarshalText() ([]byte, error) {
	return []byte(time.Time(d).Format(time.DateOnly)), nil
}

// ParseDate lê uma data "2026-12-24". Sem data, pede que seja informada (missing); com uma data que
// não existe no calendário, como 30/02, diz que ela é inválida. O erro vem no campo de code.
func ParseDate(text, code, missing string) (time.Time, error) {
	if strings.TrimSpace(text) == "" {
		return time.Time{}, InvalidField(code, missing)
	}
	date, err := time.Parse(time.DateOnly, text)
	if err != nil {
		return time.Time{}, InvalidField(code, "Data inválida. Confira o dia, o mês e o ano.")
	}
	return date, nil
}
