package function

import (
	"context"
	"fmt"
	"sync"
	"time"

	zlog "github.com/rs/zerolog/log"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/ailuracollective/sports/api/internal/athlete"
	"github.com/ailuracollective/sports/api/internal/auth"
	"github.com/ailuracollective/sports/api/internal/competition"
	"github.com/ailuracollective/sports/api/internal/discipline"
	"github.com/ailuracollective/sports/api/internal/organization"
	"github.com/ailuracollective/sports/api/internal/platform/cache/valkey"
	"github.com/ailuracollective/sports/api/internal/platform/config"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	outboxmigrations "github.com/ailuracollective/sports/api/internal/platform/mail/outbox/migrations"
	mediamigrations "github.com/ailuracollective/sports/api/internal/platform/media/migrations"
	"github.com/ailuracollective/sports/api/internal/ruleset"
)

// migrateTimeout bounds the startup migrations so a locked database fails fast
// instead of hanging the process.
const migrateTimeout = 30 * time.Second

var (
	databaseOnce sync.Once
	appDB        *bun.DB
	databaseErr  error

	cacheOnce sync.Once
	// appCache is the process-wide cache. Feature slices receive it from this
	// composition root; it owns one connection pool for the whole process. It
	// is the concrete Valkey store because the composition root also builds the
	// idempotency reservation view from it.
	appCache *valkey.Store
	cacheErr error
)

// openDatabase opens the process-wide connection pool and applies the
// migrations once. Every caller shares the same *bun.DB, which is the pool.
// It goes through the provider-neutral handle so the composition root never
// opens a driver directly; Raw() is the single, documented escape hatch.
func openDatabase(cfg config.Config) (*bun.DB, error) {
	databaseOnce.Do(func() {
		handle, err := sqlite.OpenHandle(cfg.DatabaseURL, cfg.DBMaxOpenConns)
		if err != nil {
			databaseErr = fmt.Errorf("open database: %w", err)
			return
		}
		db := handle.Raw().(*bun.DB)

		ctx, cancel := context.WithTimeout(context.Background(), migrateTimeout)
		defer cancel()
		migrations, err := allMigrations()
		if err != nil {
			_ = db.Close()
			databaseErr = fmt.Errorf("compose migrations: %w", err)
			return
		}
		if err := sqlite.Migrate(ctx, db, migrations); err != nil {
			_ = db.Close()
			databaseErr = fmt.Errorf("migrate database: %w", err)
			return
		}

		appDB = db
	})
	return appDB, databaseErr
}

// allMigrations merges every slice's migrations into one set, so a single
// startup pass applies the whole schema. Bun orders the set by migration name
// and appends duplicates silently, so ValidateMigrations runs before the set is
// applied.
func allMigrations() (*migrate.Migrations, error) {
	merged := migrate.NewMigrations()
	for _, set := range []*migrate.Migrations{auth.Migrations(), discipline.Migrations(), organization.Migrations(), athlete.Migrations(), ruleset.Migrations(), competition.Migrations(), mediamigrations.Migrations(), outboxmigrations.Migrations()} {
		for _, migration := range set.Sorted() {
			merged.Add(migration)
		}
	}
	if err := sqlite.ValidateMigrations(merged); err != nil {
		return nil, err
	}
	return merged, nil
}

// openCache builds the process-wide cache once. Opening a Valkey store does not
// contact the server, so an unavailable cache does not block startup; requests
// degrade according to CACHE_FAIL_OPEN.
func openCache(cfg config.Config) error {
	cacheOnce.Do(func() {
		store, err := valkey.Open(valkey.Options{
			Host:        cfg.CacheHost,
			Port:        cfg.CachePort,
			Password:    cfg.CachePassword,
			DB:          cfg.CacheDB,
			Namespace:   cfg.CacheNamespace,
			DefaultTTL:  cfg.CacheDefaultTTL,
			Timeout:     cfg.CacheTimeout,
			DialTimeout: cfg.CacheDialTimeout,
			FailOpen:    cfg.CacheFailOpen,
			Logger:      &zlog.Logger,
		})
		if err != nil {
			cacheErr = fmt.Errorf("open cache: %w", err)
			return
		}
		appCache = store
	})
	return cacheErr
}
