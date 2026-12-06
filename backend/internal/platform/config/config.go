// Package config lê a configuração da aplicação a partir de variáveis de ambiente.
package config

import (
	"errors"
	"fmt"
	"os"
	"time"
	_ "time/tzdata" // fusos horários embutidos, para imagens sem /usr/share/zoneinfo
)

type Config struct {
	Env         string
	DatabaseURL string
	HTTPAddr    string
	Location    *time.Location
}

func Load() (Config, error) {
	cfg := Config{
		Env:         getenv("APP_ENV", "production"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		HTTPAddr:    getenv("HTTP_ADDR", ":8000"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL é obrigatória")
	}

	location, err := time.LoadLocation(getenv("APP_TIMEZONE", "America/Sao_Paulo"))
	if err != nil {
		return Config{}, fmt.Errorf("APP_TIMEZONE inválida: %w", err)
	}
	cfg.Location = location

	return cfg, nil
}

func (c Config) IsDevelopment() bool {
	return c.Env == "development"
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
