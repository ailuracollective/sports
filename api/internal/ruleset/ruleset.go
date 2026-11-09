// Package ruleset is the versioned discipline ruleset feature slice.
package ruleset

import (
	"github.com/uptrace/bun/migrate"

	"github.com/ailuracollective/sports/api/internal/ruleset/migrations"
)

// Migrations returns the ruleset schema migrations for the composition root.
func Migrations() *migrate.Migrations {
	return migrations.Migrations()
}
