package config

import "testing"

func TestLoadRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("esperava erro sem DATABASE_URL")
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("APP_ENV", "")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("APP_TIMEZONE", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Env != "production" || cfg.HTTPAddr != ":8000" || cfg.IsDevelopment() {
		t.Fatalf("padrões inesperados: %+v", cfg)
	}
	if cfg.Location.String() != "America/Sao_Paulo" {
		t.Fatalf("fuso inesperado: %s", cfg.Location)
	}
}

func TestLoadRejectsInvalidTimezone(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("APP_TIMEZONE", "Lugar/Inexistente")
	if _, err := Load(); err == nil {
		t.Fatal("esperava erro com fuso inválido")
	}
}

func TestTrustProxyIsOffUnlessConfigured(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	for value, want := range map[string]bool{"": false, "false": false, "true": true} {
		t.Setenv("TRUST_PROXY_HEADERS", value)
		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.TrustProxy != want {
			t.Fatalf("TRUST_PROXY_HEADERS=%q: TrustProxy = %v", value, cfg.TrustProxy)
		}
	}
	t.Setenv("TRUST_PROXY_HEADERS", "talvez")
	if _, err := Load(); err == nil {
		t.Fatal("esperava erro com valor inválido")
	}
}
