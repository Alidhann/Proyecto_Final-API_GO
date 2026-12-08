package config

import (
	"reflect"
	"testing"
)

func TestLoadUsaValoresDelEntorno(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://db:5432/recipes")
	t.Setenv("PORT", "9090")
	t.Setenv("CORS_ORIGENES", " https://app.example, http://localhost:3000 ")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.DatabaseURL != "postgres://db:5432/recipes" {
		t.Fatalf("DatabaseURL = %q", cfg.DatabaseURL)
	}
	if cfg.Port != 9090 {
		t.Fatalf("Port = %d, want 9090", cfg.Port)
	}
	wantOrigins := []string{"https://app.example", "http://localhost:3000"}
	if !reflect.DeepEqual(cfg.AllowedOrigins, wantOrigins) {
		t.Fatalf("AllowedOrigins = %#v, want %#v", cfg.AllowedOrigins, wantOrigins)
	}
}

func TestLoadUsaPuertoPredeterminadoYSinOrigenes(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://db:5432/recipes")
	t.Setenv("PORT", "")
	t.Setenv("CORS_ORIGENES", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Port != puertoPredeterminado {
		t.Fatalf("Port = %d, want %d", cfg.Port, puertoPredeterminado)
	}
	if len(cfg.AllowedOrigins) != 0 {
		t.Fatalf("AllowedOrigins = %#v, want none", cfg.AllowedOrigins)
	}
}

func TestLoadRechazaConfiguracionInvalida(t *testing.T) {
	tests := []struct {
		name        string
		databaseURL string
		port        string
		origins     string
	}{
		{name: "falta DATABASE_URL", port: "8080"},
		{name: "puerto inválido", databaseURL: "postgres://db/recipes", port: "70000"},
		{name: "origen inválido", databaseURL: "postgres://db/recipes", port: "8080", origins: "https://example.com/path"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", test.databaseURL)
			t.Setenv("PORT", test.port)
			t.Setenv("CORS_ORIGENES", test.origins)

			if _, err := Load(); err == nil {
				t.Fatal("Load() succeeded for invalid configuration")
			}
		})
	}
}
