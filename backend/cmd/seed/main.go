package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"internaljobsite/internal/platform/config"
	"internaljobsite/internal/platform/database"
	"internaljobsite/internal/reviews"
	"internaljobsite/internal/seed"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if !cfg.IsDevelopment() {
		return errors.New("só roda com APP_ENV=development")
	}

	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool); err != nil {
		return err
	}

	count, err := seed.Run(ctx, pool, reviews.DateOf(time.Now().In(cfg.Location)))
	if err != nil {
		return err
	}
	fmt.Printf("Dados de exemplo prontos: %d pessoas.\n", count)
	return nil
}
