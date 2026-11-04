package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Setenv("ALLOWED_ORIGIN", "https://example.com, https://other.example")
	t.Setenv("ALLOWED_METHODS", "")
	t.Setenv("ALLOWED_HEADERS", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got, want := len(cfg.AllowedOrigins), 2; got != want {
		t.Fatalf("AllowedOrigins len = %d, want %d", got, want)
	}
	if got := cfg.AllowedOrigins[1]; got != "https://other.example" {
		t.Errorf("AllowedOrigins[1] = %q, want trimmed value", got)
	}
	if got, want := cfg.AllowedMethods, []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"}; !slices.Equal(got, want) {
		t.Errorf("AllowedMethods = %v, want %v", got, want)
	}
	if got := cfg.AllowedHeaders; len(got) != 2 || got[1] != "Authorization" {
		t.Errorf("AllowedHeaders = %v, want the default list", got)
	}
	if cfg.DatabaseURL == "" {
		t.Error("DatabaseURL is empty, want a default DSN")
	}
	if got := cfg.DBMaxOpenConns; got != 1 {
		t.Errorf("DBMaxOpenConns = %d, want 1", got)
	}
}

func TestLoadDBMaxOpenConns(t *testing.T) {
	t.Setenv("DB_MAX_OPEN_CONNS", "8")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got := cfg.DBMaxOpenConns; got != 8 {
		t.Errorf("DBMaxOpenConns = %d, want 8", got)
	}
}

func TestLoadInvalidDBMaxOpenConns(t *testing.T) {
	t.Setenv("DB_MAX_OPEN_CONNS", "many")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want an error for a non-numeric pool size")
	}
}

func TestLoadNegativeDBMaxOpenConns(t *testing.T) {
	t.Setenv("DB_MAX_OPEN_CONNS", "-1")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want an error for a negative pool size")
	}
}

func TestLoadEnv(t *testing.T) {
	dir := t.TempDir()
	content := "# comment\n\nENGTEST_A=\"x y\"\nENGTEST_B='q'\nexport ENGTEST_C=1\nENGTEST_D=\nENGTEST_E=keep\n"
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ENGTEST_E", "existing")
	t.Chdir(dir)

	if _, err := Load(); err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	for key, want := range map[string]string{
		"ENGTEST_A": "x y",
		"ENGTEST_B": "q",
		"ENGTEST_C": "1",
		"ENGTEST_D": "",
		"ENGTEST_E": "existing",
	} {
		if got := os.Getenv(key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}
