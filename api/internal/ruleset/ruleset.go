// Package ruleset is the versioned discipline ruleset feature slice.
package ruleset

import (
	"github.com/uptrace/bun/migrate"

	"github.com/ailuracollective/sports/api/internal/platform/statemachine"
	"github.com/ailuracollective/sports/api/internal/ruleset/domain"
	"github.com/ailuracollective/sports/api/internal/ruleset/migrations"
)

// Migrations returns the ruleset schema migrations for the composition root.
func Migrations() *migrate.Migrations {
	return migrations.Migrations()
}

// Definition returns the revision lifecycle definition for the shared state
// machine registry.
func Definition() statemachine.Definition {
	return domain.Definition()
}
