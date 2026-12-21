// Comando maintenance apaga o que passou do prazo de guarda: roda ao subir e depois todo dia às 03:00.
// Conecta com o papel ijs_maintenance, sem acesso aos dados pessoais. Com -once, roda uma vez e sai.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"internaljobsite/internal/maintenance"
	"internaljobsite/internal/platform/database"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("limpeza encerrada com erro", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	once := flag.Bool("once", false, "roda a limpeza uma vez e sai")
	flag.Parse()

	url := os.Getenv("MAINTENANCE_DATABASE_URL")
	if url == "" {
		return errors.New("MAINTENANCE_DATABASE_URL é obrigatória")
	}
	location, err := time.LoadLocation(envOr("APP_TIMEZONE", "America/Sao_Paulo"))
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()

	for {
		result, err := maintenance.Run(ctx, pool)
		if err != nil {
			// Uma falha não derruba o serviço: a próxima rodada tenta de novo.
			logger.Error("limpeza por prazo falhou", "error", err)
			if *once {
				return err
			}
		} else {
			logger.Info("limpeza por prazo concluída", "apagados", result)
		}
		if *once {
			return nil
		}
		next := maintenance.NextRun(time.Now().In(location))
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(time.Until(next)):
		}
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
