package database

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

// Migrate applies the pending migrations and tracks them in bun_migrations.
// Call it once at startup; it is safe to call on every start.
func Migrate(ctx context.Context, db *bun.DB, migrations *migrate.Migrations) error {
	migrator := migrate.NewMigrator(db, migrations, migrate.WithMarkAppliedOnSuccess(true))
	if err := migrator.Init(ctx); err != nil {
		return err
	}
	if _, err := migrator.Migrate(ctx); err != nil {
		return err
	}
	return nil
}

// ValidateMigrations rejects two migrations that share the 14-digit prefix Bun
// stores as the applied identity. Bun appends duplicates silently, so a module
// reusing an applied prefix would be applied twice instead of skipped.
func ValidateMigrations(migrations *migrate.Migrations) error {
	seen := make(map[string]struct{}, len(migrations.Sorted()))
	for _, migration := range migrations.Sorted() {
		if _, ok := seen[migration.Name]; ok {
			return fmt.Errorf("duplicate migration prefix %q", migration.Name)
		}
		seen[migration.Name] = struct{}{}
	}
	return nil
}
