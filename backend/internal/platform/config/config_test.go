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
	t.Setenv("APP_PUBLIC_URL", "https://192.168.0.50")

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
	t.Setenv("APP_PUBLIC_URL", "https://192.168.0.50")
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

func TestPublicURLIsRequiredInProduction(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("APP_ENV", "production")
	t.Setenv("APP_PUBLIC_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("produção subiu sem APP_PUBLIC_URL")
	}
	t.Setenv("APP_ENV", "development")
	cfg, err := Load()
	if err != nil || cfg.PublicURL != "http://localhost:5173" {
		t.Fatalf("desenvolvimento sem APP_PUBLIC_URL: %q, %v", cfg.PublicURL, err)
	}
}

func TestParsePublicURL(t *testing.T) {
	accepted := map[string]string{
		"https://192.168.0.50":          "https://192.168.0.50",
		"https://192.168.0.50/":         "https://192.168.0.50",
		" https://RH.Marking.lan:8443 ": "https://rh.marking.lan:8443",
		"https://[fd00::50]":            "https://[fd00::50]",
	}
	for raw, want := range accepted {
		got, err := parsePublicURL(raw, false)
		if err != nil || got != want {
			t.Errorf("%q: %q, %v (esperava %q)", raw, got, err, want)
		}
	}
	refused := []string{
		"http://192.168.0.50", // sem TLS: o cookie Secure não funciona
		"https://localhost",   // só vale no próprio servidor
		"https://LOCALHOST:8443",
		"https://app.localhost",
		"https://127.0.0.1",
		"https://[::1]",
		"https://0.0.0.0",
		"https://user:senha@192.168.0.50", // credenciais no endereço
		"https://192.168.0.50/rh",         // caminho
		"https://192.168.0.50?x=1",
		"https://192.168.0.50#x",
		"https://192.168.0.50:99999",
		"https://",
		"192.168.0.50",
		"javascript:alert(1)",
		"ftp://192.168.0.50",
	}
	for _, raw := range refused {
		if got, err := parsePublicURL(raw, false); err == nil {
			t.Errorf("%q aceito em produção como %q", raw, got)
		}
	}
	if got, err := parsePublicURL("http://localhost:5174", true); err != nil || got != "http://localhost:5174" {
		t.Errorf("desenvolvimento com http e localhost: %q, %v", got, err)
	}
}
