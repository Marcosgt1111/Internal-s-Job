package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSecurityHeadersOnEveryResponse(t *testing.T) {
	handler := NewHandler(fakePinger{}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	// Rota existente, método errado e rota inexistente: todas levam os cabeçalhos.
	requests := []*http.Request{
		httptest.NewRequest(http.MethodGet, "/api/health", nil),
		httptest.NewRequest(http.MethodPost, "/api/health", nil),
		httptest.NewRequest(http.MethodGet, "/api/nao-existe", nil),
	}
	want := map[string]string{
		"Content-Security-Policy": "default-src 'none'; frame-ancestors 'none'",
		"X-Content-Type-Options":  "nosniff",
		"X-Frame-Options":         "DENY",
		"Referrer-Policy":         "no-referrer",
		"Cache-Control":           "no-store",
	}
	for _, req := range requests {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		for name, value := range want {
			if got := rec.Header().Get(name); got != value {
				t.Errorf("%s %s: %s = %q, esperado %q", req.Method, req.URL.Path, name, got, value)
			}
		}
	}
}

func TestClientIP(t *testing.T) {
	cases := []struct {
		name       string
		remoteAddr string
		realIP     string
		forwarded  string
		trustProxy bool
		want       string
	}{
		{"sem proxy usa a conexão", "203.0.113.7:51000", "", "", false, "203.0.113.7"},
		{"sem proxy ignora cabeçalhos forjados", "203.0.113.7:51000", "10.0.0.1", "10.0.0.2", false, "203.0.113.7"},
		{"atrás do nginx usa X-Real-IP", "172.18.0.5:40000", "198.51.100.20", "", true, "198.51.100.20"},
		{"nunca usa X-Forwarded-For", "172.18.0.5:40000", "198.51.100.20", "10.9.9.9", true, "198.51.100.20"},
		{"X-Real-IP inválido cai na conexão", "172.18.0.5:40000", "não-é-ip", "", true, "172.18.0.5"},
		{"IPv6", "[2001:db8::1]:443", "", "", false, "2001:db8::1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/health", nil)
			r.RemoteAddr = tc.remoteAddr
			if tc.realIP != "" {
				r.Header.Set("X-Real-IP", tc.realIP)
			}
			if tc.forwarded != "" {
				r.Header.Set("X-Forwarded-For", tc.forwarded)
			}
			if got := ClientIP(r, tc.trustProxy); got != tc.want {
				t.Fatalf("ClientIP = %q, esperado %q", got, tc.want)
			}
		})
	}
}
