package httpapi

import "time"

// Date é uma data sem horário. No JSON aparece como "2026-12-24", sem fuso para confundir.
type Date time.Time

func (d Date) MarshalText() ([]byte, error) {
	return []byte(time.Time(d).Format(time.DateOnly)), nil
}
