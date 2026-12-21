package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"internaljobsite/internal/accounts"
	"internaljobsite/internal/dashboard"
	"internaljobsite/internal/employees"
	"internaljobsite/internal/organization"
	"internaljobsite/internal/platform/config"
	"internaljobsite/internal/platform/database"
	"internaljobsite/internal/platform/httpapi"
	"internaljobsite/internal/promotions"
	"internaljobsite/internal/reviews"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("api encerrada com erro", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	accountsService, err := accounts.NewService(pool)
	if err != nil {
		return err
	}
	accountsHandler := accounts.NewHandler(accountsService, logger, cfg.TrustProxy, cfg.PublicURL)
	employeesHandler := employees.NewHandler(employees.NewService(pool, cfg.Location), accountsHandler, logger)
	reviewsHandler := reviews.NewHandler(reviews.NewService(pool, cfg.Location), accountsHandler, logger)
	dashboardHandler := dashboard.NewHandler(dashboard.NewService(pool, cfg.Location), accountsHandler, logger)
	organizationHandler := organization.NewHandler(organization.NewService(pool), accountsHandler, logger)
	promotionsHandler := promotions.NewHandler(promotions.NewService(pool, cfg.Location), accountsHandler, logger)

	// As migrações rodam antes, no comando cmd/migrate, com o usuário dono do banco.
	server := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: httpapi.NewHandler(pool, logger,
			accountsHandler, employeesHandler, reviewsHandler, dashboardHandler, organizationHandler,
			promotionsHandler),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("api iniciada", "addr", cfg.HTTPAddr, "env", cfg.Env)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	logger.Info("encerrando api")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}
