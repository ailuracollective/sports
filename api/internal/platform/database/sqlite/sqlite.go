// Package sqlite is the Bun + SQLite implementation of database.Handle.
//
// It is the only package in the API that imports github.com/uptrace/bun and
// modernc.org/sqlite. Everything else depends on database.Handle (or the
// concrete Open below for adapter-level tests), so swapping the ORM or the
// database means replacing this package (and the adapter query code) without
// touching use cases, handlers or the rest of platform code.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/migrate"
	"modernc.org/sqlite"

	"github.com/ailuracollective/sports/api/internal/platform/database"
)

// handle wraps *bun.DB and implements database.Handle.
type handle struct {
	db *bun.DB
}

// tx wraps bun.Tx and implements database.Tx.
type tx struct {
	bun.Tx
}

func (t *tx) Raw() any { return t.Tx }

// Open returns a *bun.DB backed by SQLite (concrete, for adapter-level code and
// tests that need the query DSL). The driver is pure Go (no CGO).
func Open(dsn string, maxOpenConns int) (*bun.DB, error) {
	sqldb, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	sqldb.SetMaxOpenConns(maxOpenConns)
	return bun.NewDB(sqldb, sqlitedialect.New()), nil
}

// OpenHandle returns a database.Handle backed by Bun on SQLite.
func OpenHandle(dsn string, maxOpenConns int) (database.Handle, error) {
	db, err := Open(dsn, maxOpenConns)
	if err != nil {
		return nil, err
	}
	return &handle{db: db}, nil
}

func (h *handle) Close() error { return h.db.Close() }

func (h *handle) Ping(ctx context.Context) error { return h.db.PingContext(ctx) }

func (h *handle) RunInTx(ctx context.Context, fn func(ctx context.Context, t database.Tx) error) error {
	return h.db.RunInTx(ctx, nil, func(ctx context.Context, bunTx bun.Tx) error {
		return fn(ctx, &tx{Tx: bunTx})
	})
}

func (h *handle) Raw() any { return h.db }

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
// stores as the applied identity.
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

// IsBusy reports whether err is a SQLite busy error.
func IsBusy(err error) bool {
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		return false
	}
	const (
		sqliteBusy         = 5   // SQLITE_BUSY
		sqliteBusySnapshot = 517 // SQLITE_BUSY_SNAPSHOT
	)
	return sqliteErr.Code() == sqliteBusy || sqliteErr.Code() == sqliteBusySnapshot
}

// IsConstraintViolation reports whether err is a SQLite primary key or unique
// constraint violation.
func IsConstraintViolation(err error) bool {
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		return false
	}
	const (
		sqliteConstraintPrimaryKey = 1555 // SQLITE_CONSTRAINT_PRIMARYKEY
		sqliteConstraintUnique     = 2067 // SQLITE_CONSTRAINT_UNIQUE
	)
	switch sqliteErr.Code() {
	case sqliteConstraintPrimaryKey, sqliteConstraintUnique:
		return true
	}
	return false
}
