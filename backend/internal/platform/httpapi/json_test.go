package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// echoModule é uma rota de teste que exige JSON com um campo conhecido.
type echoModule struct{}

func (echoModule) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/echo", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Name string `json:"name"`
		}
		if DecodeJSON(w, r, &body) {
			w.WriteHeader(http.StatusNoContent)
		}
	})
}

func TestWritesAreProtected(t *testing.T) {
	valid := `{"name":"ana"}`
	cases := []struct {
		name, body string
		headers    map[string]string
		want       int
	}{
		{"mesma origem", valid, map[string]string{"Sec-Fetch-Site": "same-origin"}, http.StatusNoContent},
		{"cliente sem navegador", valid, nil, http.StatusNoContent},
		{"outro site", valid, map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
		{"outro subdomínio", valid, map[string]string{"Sec-Fetch-Site": "same-site"}, http.StatusForbidden},
		{"navegador antigo, outra origem", valid, map[string]string{"Origin": "https://mal.example"}, http.StatusForbidden},
		{"navegador antigo, mesma origem com porta", valid, map[string]string{"Origin": "http://site.example:8080"}, http.StatusNoContent},
		{"formulário comum", valid, map[string]string{"Content-Type": "text/plain"}, http.StatusUnsupportedMediaType},
		{"json quebrado", `{"name":`, nil, http.StatusBadRequest},
		{"campo desconhecido", `{"role":"admin"}`, nil, http.StatusBadRequest},
		{"dois valores", valid + valid, nil, http.StatusBadRequest},
		{"corpo enorme", `{"name":"` + strings.Repeat("a", maxBodyBytes) + `"}`, nil, http.StatusRequestEntityTooLarge},
	}
	handler := NewHandler(fakePinger{}, slog.New(slog.NewTextHandler(io.Discard, nil)), echoModule{})

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "http://site.example:8080/api/echo", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			for key, value := range tc.headers {
				req.Header.Set(key, value)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, esperado %d: %s", rec.Code, tc.want, rec.Body)
			}
		})
	}
}
