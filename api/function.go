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
	"github.com/rs/zerolog"
	zlog "github.com/rs/zerolog/log"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/ailuracollective/sports/api/internal/auth"
	"github.com/ailuracollective/sports/api/internal/discipline"
	disciplineAdapter "github.com/ailuracollective/sports/api/internal/discipline/adapter"
	"github.com/ailuracollective/sports/api/internal/docs"
	"github.com/ailuracollective/sports/api/internal/health"
	"github.com/ailuracollective/sports/api/internal/platform/cache"
	"github.com/ailuracollective/sports/api/internal/platform/cache/valkey"
	"github.com/ailuracollective/sports/api/internal/platform/capability"
	"github.com/ailuracollective/sports/api/internal/platform/capability/builtin"
	"github.com/ailuracollective/sports/api/internal/platform/config"
	"github.com/ailuracollective/sports/api/internal/platform/database"
	"github.com/ailuracollective/sports/api/internal/platform/idempotency"
	"github.com/ailuracollective/sports/api/internal/platform/mail"
	"github.com/ailuracollective/sports/api/internal/platform/mail/logger"
	outboxmigrations "github.com/ailuracollective/sports/api/internal/platform/mail/outbox/migrations"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox/processor"
	outboxsqlite "github.com/ailuracollective/sports/api/internal/platform/mail/outbox/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/mail/smtp"
	"github.com/ailuracollective/sports/api/internal/platform/statemachine"
	"github.com/ailuracollective/sports/api/internal/platform/statemachine/looplab"
	"github.com/ailuracollective/sports/api/internal/platform/web"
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

	reservations, err := appCache.Idempotency("idempotency")
	if err != nil {
		return nil, fmt.Errorf("idempotency reservations: %w", err)
	}
	service, err := newIdempotencyService(cfg, reservations)
	if err != nil {
		return nil, err
	}

	return buildRouter(cfg, logger, db, appCache, service)
}

// buildRouter assembles the HTTP app from ready dependencies. router is the
// production caller; tests inject an isolated database, cache and idempotency
// service instead of the process-wide singletons.
func buildRouter(cfg config.Config, logger zerolog.Logger, db *bun.DB, store cache.Store, service *idempotency.Service) (*gin.Engine, error) {
	r, err := web.New(cfg, logger)
	if err != nil {
		return nil, err
	}
	docs.Register(r)
	health.Register(r)

	capabilityRegistry := capability.NewRegistry()
	if err := capabilityRegistry.Register(builtin.Definitions()...); err != nil {
		return nil, fmt.Errorf("register capabilities: %w", err)
	}
	if err := capabilityRegistry.Freeze(); err != nil {
		return nil, fmt.Errorf("freeze capabilities: %w", err)
	}

	if err := auth.Bootstrap(cfg, db); err != nil {
		return nil, err
	}
	transport, err := newMailTransport(cfg)
	if err != nil {
		return nil, err
	}
	if err := auth.Register(r, cfg, db, store, transport, service); err != nil {
		return nil, err
	}
	machines, err := newStateMachines()
	if err != nil {
		return nil, err
	}
	discipline.Register(r, discipline.Deps{
		DB:            db,
		Authenticator: auth.Authenticator(cfg, db),
		Checker:       auth.Permissions(db),
	})
	if err := ruleset.Register(r, ruleset.Deps{
		DB:              db,
		ModalityCatalog: disciplineAdapter.NewModalityRepository(db),
		Catalog:         capabilityRegistry,
		Machines:        machines,
		Authenticator:   auth.Authenticator(cfg, db),
		Checker:         auth.Permissions(db),
	}); err != nil {
		return nil, fmt.Errorf("register ruleset routes: %w", err)
	}
	if err := registerMailWorker(r, cfg, db, transport); err != nil {
		return nil, err
	}
	return r, nil
}

// registerMailWorker mounts the durable outbox worker. The endpoint is absent
// unless MAIL_WORKER_TOKEN is configured, so a deployment cannot expose an
// unauthenticated worker; Cloud Run IAM is the outer layer, the token the
// inner one.
func registerMailWorker(r *gin.Engine, cfg config.Config, db *bun.DB, transport mail.Transport) error {
	worker, err := processor.New(outboxsqlite.New(db), transport, processor.Options{
		Lease:       cfg.MailWorkerLease,
		Batch:       cfg.MailWorkerBatch,
		BackoffBase: cfg.MailWorkerBackoffBase,
		BackoffMax:  cfg.MailWorkerBackoffMax,
		Jitter:      cfg.MailWorkerJitter,
		Logger:      &zlog.Logger,
	})
	if err != nil {
		return fmt.Errorf("mail worker: %w", err)
	}
	if cfg.MailWorkerToken == "" {
		return nil
	}
	handler, err := processor.Handler(worker, cfg.MailWorkerToken)
	if err != nil {
		return fmt.Errorf("mail worker handler: %w", err)
	}
	r.POST("/internal/mail/process", handler)
	return nil
}

// newMailTransport builds the process-wide mail transport. MAIL_ADAPTER picks
// the delivery: "smtp" over SMTP, or the "logger" adapter, the default, which
// logs the message envelope instead of sending it so development needs no mail
// server.
func newMailTransport(cfg config.Config) (mail.Transport, error) {
	switch cfg.MailAdapter {
	case "logger":
		return logger.New(&zlog.Logger), nil
	case "smtp":
		transport, err := smtp.New(smtp.Config{
			Host:     cfg.SMTPHost,
			Port:     cfg.SMTPPort,
			Username: cfg.SMTPUsername,
			Password: cfg.SMTPPassword,
			TLS:      cfg.SMTPTLS,
		})
		if err != nil {
			return nil, fmt.Errorf("build smtp transport: %w", err)
		}
		return transport, nil
	default:
		return nil, fmt.Errorf("mail adapter %q is neither \"smtp\" nor \"logger\"", cfg.MailAdapter)
	}
}

// newIdempotencyService builds the one service shared by every protected
// route. The state-machine registry is frozen before the service is built, so
// a missing definition or an invalid option stops the process at startup.
func newIdempotencyService(cfg config.Config, reservations cache.IdempotencyStore) (*idempotency.Service, error) {
	machines, err := newStateMachines()
	if err != nil {
		return nil, err
	}
	lifecycle, err := idempotency.NewLifecycle(machines)
	if err != nil {
		return nil, fmt.Errorf("idempotency lifecycle: %w", err)
	}

	service, err := idempotency.NewService(reservations, lifecycle, idempotency.Options{
		LeaseTTL:             cfg.IdempotencyLeaseTTL,
		RetentionTTL:         cfg.IdempotencyRetentionTTL,
		MaxRequestBodyBytes:  cfg.IdempotencyMaxRequestBodyBytes,
		MaxResponseBodyBytes: cfg.IdempotencyMaxResponseBodyBytes,
		Logger:               &zlog.Logger,
	})
	if err != nil {
		return nil, fmt.Errorf("idempotency service: %w", err)
	}
	return service, nil
}

// newStateMachines builds a state machine service over a registry holding
// both lifecycle definitions. Each caller gets its own registry and service;
// the definitions are frozen, so the machines are stateless and share nothing.
func newStateMachines() (statemachine.Service, error) {
	registry := statemachine.NewRegistry()
	if err := registry.Register(idempotency.Definition(), ruleset.Definition()); err != nil {
		return nil, fmt.Errorf("register state machine definitions: %w", err)
	}
	registry.Freeze()

	machines, err := looplab.NewService(registry)
	if err != nil {
		return nil, fmt.Errorf("idempotency state machine: %w", err)
	}
	return machines, nil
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
		migrations, err := allMigrations()
		if err != nil {
			_ = db.Close()
			databaseErr = fmt.Errorf("compose migrations: %w", err)
			return
		}
		if err := database.Migrate(ctx, db, migrations); err != nil {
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
	for _, set := range []*migrate.Migrations{auth.Migrations(), discipline.Migrations(), ruleset.Migrations(), outboxmigrations.Migrations()} {
		for _, migration := range set.Sorted() {
			merged.Add(migration)
		}
	}
	if err := database.ValidateMigrations(merged); err != nil {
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
