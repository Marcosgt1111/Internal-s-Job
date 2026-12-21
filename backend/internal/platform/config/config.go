// Package config lê a configuração da aplicação a partir de variáveis de ambiente.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
	_ "time/tzdata" // fusos horários embutidos, para imagens sem /usr/share/zoneinfo
)

type Config struct {
	Env         string
	DatabaseURL string
	HTTPAddr    string
	Location    *time.Location
	// TrustProxy: a API só é acessível pelo nginx, que define o X-Real-IP.
	TrustProxy bool
	// PublicURL: endereço do sistema na rede, base dos links de senha (APP_PUBLIC_URL).
	PublicURL string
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

	cfg.TrustProxy, err = strconv.ParseBool(getenv("TRUST_PROXY_HEADERS", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("TRUST_PROXY_HEADERS inválida: %w", err)
	}

	cfg.PublicURL, err = parsePublicURL(os.Getenv("APP_PUBLIC_URL"), cfg.IsDevelopment())
	if err != nil {
		return Config{}, err
	}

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
