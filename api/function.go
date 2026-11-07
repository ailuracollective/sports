// Package function is the composition root for the Cloud Run functions: it
// wires the shared HTTP layer with every feature and registers the handlers.
package function

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/GoogleCloudPlatform/functions-framework-go/functions"
	"github.com/gin-gonic/gin"
	zlog "github.com/rs/zerolog/log"
	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/auth"
	"github.com/ailuracollective/sports/api/internal/docs"
	"github.com/ailuracollective/sports/api/internal/health"
	"github.com/ailuracollective/sports/api/internal/platform/cache"
	"github.com/ailuracollective/sports/api/internal/platform/cache/valkey"
	"github.com/ailuracollective/sports/api/internal/platform/config"
	"github.com/ailuracollective/sports/api/internal/platform/database"
	"github.com/ailuracollective/sports/api/internal/platform/web"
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
	// composition root; it owns one connection pool for the whole process.
	appCache cache.Store
	cacheErr error
)

func init() {
	r, err := router()
	if err != nil {
		log.Fatalf("sports api: %v", err)
	}
	functions.HTTP("Health", r.ServeHTTP)
}

// router assembles the app: shared middleware plus each feature's routes.
func router() (*gin.Engine, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	// The logger is process-wide: feature packages use the zerolog global it
	// installs, and the HTTP layer logs every request through it.
	logger, err := web.NewLogger(cfg)
	if err != nil {
		return nil, err
	}

	db, err := openDatabase(cfg)
	if err != nil {
		return nil, err
	}
	if err := openCache(cfg); err != nil {
		return nil, err
	}

	r, err := web.New(cfg, logger)
	if err != nil {
		return nil, err
	}
	docs.Register(r)
	health.Register(r)
	if err := auth.Bootstrap(cfg, db); err != nil {
		return nil, err
	}
	if err := auth.Register(r, cfg, db, appCache); err != nil {
		return nil, err
	}
	return r, nil
}

// openDatabase opens the process-wide connection pool and applies the
// migrations once. Every caller shares the same *bun.DB, which is the pool.
func openDatabase(cfg config.Config) (*bun.DB, error) {
	databaseOnce.Do(func() {
		db, err := database.Open(cfg.DatabaseURL, cfg.DBMaxOpenConns)
		if err != nil {
			databaseErr = fmt.Errorf("open database: %w", err)
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), migrateTimeout)
		defer cancel()
		if err := database.Migrate(ctx, db, auth.Migrations()); err != nil {
			_ = db.Close()
			databaseErr = fmt.Errorf("migrate database: %w", err)
			return
		}

		appDB = db
	})
	return appDB, databaseErr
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
