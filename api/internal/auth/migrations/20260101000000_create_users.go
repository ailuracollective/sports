// Package migrations defines the authentication schema migrations.
package migrations

import (
	"context"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

// Migrations returns the auth migrations. Registration happens in the file that
// defines each migration because Bun derives the migration name from the
// caller's file name.
func Migrations() *migrate.Migrations {
	m := migrate.NewMigrations()
	registerUsers(m)
	registerRevokedTokens(m)
	registerRefreshTokens(m)
	registerPasswordResets(m)
	registerUserRoles(m)
	registerRepairUsersColumns(m)
	registerPermissions(m)
	registerCatalogPermissions(m)
	registerOrganizationPermissions(m)
	registerOrganizationReactivatePermissions(m)
	registerRemoveUnusedOrganizationReactivatePermissions(m)
	registerRemoveNeighborhoodLifecycle(m)
	registerAthletePermissions(m)
	registerCompetitionPermissions(m)
	return m
}

func registerUsers(m *migrate.Migrations) {
	m.MustRegister(createUsers, dropUsers)
}

func createUsers(ctx context.Context, db *bun.DB) error {
	_, err := db.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS users (
    id            TEXT PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    name          TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMP NOT NULL,
    updated_at    TIMESTAMP NOT NULL
)`)
	return err
}

func dropUsers(ctx context.Context, db *bun.DB) error {
	_, err := db.ExecContext(ctx, `DROP TABLE IF EXISTS users`)
	return err
}
