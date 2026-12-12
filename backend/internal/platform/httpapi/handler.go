// Package httpapi monta as rotas HTTP da API.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// Pinger é o que a verificação de saúde precisa do banco.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Module registra as rotas de uma área da aplicação (contas, colaboradores...).
type Module interface {
	Register(mux *http.ServeMux)
}

func NewHandler(database Pinger, logger *slog.Logger, modules ...Module) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", health(database, logger))
	for _, module := range modules {
		module.Register(mux)
	}
	return securityHeaders(sameOriginOnly(limitBody(mux)))
}

func health(database Pinger, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := database.Ping(ctx); err != nil {
			logger.Warn("banco indisponível", "error", err)
			WriteJSON(w, http.StatusServiceUnavailable, map[string]string{
				"status":   "error",
				"database": "unavailable",
			})
			return
		}
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "database": "ok"})
	}
}
