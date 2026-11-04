// Package migrations defines the authentication schema migrations.
package migrations

import (
	"context"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

// Migrations returns the auth migrations. Registering from this file is
// deliberate: Bun derives the migration name from the caller's file name, so
// the timestamp prefix here is the migration order.
func Migrations() *migrate.Migrations {
	m := migrate.NewMigrations()
	m.MustRegister(createUsers, dropUsers)
	return m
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
