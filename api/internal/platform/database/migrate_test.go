package database

import (
	"strings"
	"testing"

	"github.com/uptrace/bun/migrate"
)

func TestValidateMigrationsRejectsDuplicatePrefixes(t *testing.T) {
	m := migrate.NewMigrations()
	m.Add(migrate.Migration{Name: "20260101000000"})
	m.Add(migrate.Migration{Name: "20260101000000"})

	err := ValidateMigrations(m)
	if err == nil || !strings.Contains(err.Error(), "duplicate migration prefix") {
		t.Fatalf("ValidateMigrations() error = %v, want a duplicate prefix error", err)
	}
}
