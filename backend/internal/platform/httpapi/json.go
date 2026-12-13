package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// WriteError responde no formato único de erro da API. O code é estável, para o frontend;
// a message é para a pessoa e nunca traz detalhes internos.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, map[string]map[string]string{
		"error": {"code": code, "message": message},
	})
}

// FieldError aponta o campo inválido de um formulário. Code identifica o campo no frontend.
type FieldError struct {
	Code, Message string
}

func (e *FieldError) Error() string { return e.Message }

func InvalidField(code, message string) error {
	return &FieldError{Code: code, Message: message}
}

// DecodeJSON lê o corpo em target. Se for inválido, já responde com o erro e devolve false.
func DecodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		WriteError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Envie os dados em JSON.")
		return false
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err = decoder.Decode(target)
	if err == nil {
		// Depois do objeto, o corpo tem que acabar.
		if _, err = decoder.Token(); errors.Is(err, io.EOF) {
			return true
		}
	}

	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		WriteError(w, http.StatusRequestEntityTooLarge, "body_too_large", "Os dados enviados são grandes demais.")
		return false
	}
	WriteError(w, http.StatusBadRequest, "invalid_json", "Os dados enviados são inválidos.")
	return false
}
