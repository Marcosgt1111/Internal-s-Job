package httpapi

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// securityHeaders aplica os cabeçalhos de segurança a todas as respostas da API.
// A API só devolve JSON, então a política pode ser a mais restrita possível.
// Os cabeçalhos das páginas do frontend ficam no nginx (frontend/security-headers.conf).
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// ClientIP devolve o IP de quem fez a requisição, para rate limit e auditoria.
//
// Com trustProxy (API atrás do nginx), usa o X-Real-IP: o nginx sempre sobrescreve esse
// cabeçalho com o endereço da conexão, então o cliente não consegue forjá-lo. Sem proxy,
// os cabeçalhos são ignorados e vale o endereço da conexão. O X-Forwarded-For nunca é
// usado, porque o cliente pode incluir nele qualquer valor.
func ClientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if ip, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get("X-Real-IP"))); err == nil {
			return ip.Unmap().String()
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
