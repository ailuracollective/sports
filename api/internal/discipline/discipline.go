// Package discipline is the sports discipline catalog feature slice.
package discipline

import (
	"github.com/uptrace/bun/migrate"

	"github.com/ailuracollective/sports/api/internal/discipline/migrations"
)

// Migrations returns the discipline schema migrations for the composition root.
func Migrations() *migrate.Migrations {
	return migrations.Migrations()
}
