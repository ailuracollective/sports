package function

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	zlog "github.com/rs/zerolog/log"
	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/athlete"
	"github.com/ailuracollective/sports/api/internal/auth"
	"github.com/ailuracollective/sports/api/internal/competition"
	"github.com/ailuracollective/sports/api/internal/discipline"
	disciplineAdapter "github.com/ailuracollective/sports/api/internal/discipline/adapter"
	"github.com/ailuracollective/sports/api/internal/docs"
	"github.com/ailuracollective/sports/api/internal/health"
	"github.com/ailuracollective/sports/api/internal/organization"
	"github.com/ailuracollective/sports/api/internal/platform/cache"
	"github.com/ailuracollective/sports/api/internal/platform/capability"
	"github.com/ailuracollective/sports/api/internal/platform/capability/builtin"
	"github.com/ailuracollective/sports/api/internal/platform/config"
	"github.com/ailuracollective/sports/api/internal/platform/disk/gcp"
	"github.com/ailuracollective/sports/api/internal/platform/idempotency"
	"github.com/ailuracollective/sports/api/internal/platform/mail"
	"github.com/ailuracollective/sports/api/internal/platform/mail/logger"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox/processor"
	outboxsqlite "github.com/ailuracollective/sports/api/internal/platform/mail/outbox/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/mail/smtp"
	mediasqlite "github.com/ailuracollective/sports/api/internal/platform/media/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/objectstore"
	objectgcs "github.com/ailuracollective/sports/api/internal/platform/objectstore/gcs"
	"github.com/ailuracollective/sports/api/internal/platform/statemachine"
	"github.com/ailuracollective/sports/api/internal/platform/statemachine/looplab"
	"github.com/ailuracollective/sports/api/internal/platform/web"
	"github.com/ailuracollective/sports/api/internal/ruleset"
)

// buildRouter assembles the HTTP app from ready dependencies. router is the
// production caller; tests inject an isolated database, cache and idempotency
// service instead of the process-wide singletons. The authenticator, the
// permission checker and the state machines are the shared ones: every slice
// that needs them receives the same instances.
func buildRouter(cfg config.Config, logger zerolog.Logger, db *bun.DB, store cache.Store, service *idempotency.Service, machines statemachine.Service) (*gin.Engine, error) {
	r, err := web.New(cfg, logger)
	if err != nil {
		return nil, err
	}
	docs.Register(r)
	diskProbe := diskProbe(cfg)
	health.Register(r, health.Deps{
		Database: func(ctx context.Context) error { return db.PingContext(ctx) },
		Cache:    cacheProbe(store),
		// Password reset email is asynchronous; "configured" only says a real
		// transport exists, not that the provider is reachable right now.
		MailConfigured: cfg.MailAdapter == "smtp",
		// Sentry is probed like the disk adapter: a reachable endpoint reports
		// up, an unreachable or unconfigured one reports down/disabled.
		Sentry: sentryProbe(cfg),
		Disk:   diskProbe,
	})

	// Report panics to Sentry when configured.
	if cfg.LogAdapter == "sentry" {
		r.Use(func(c *gin.Context) {
			defer func() {
				if rv := recover(); rv != nil {
					sentry.CurrentHub().Recover(rv)
					sentry.Flush(2 * time.Second)
					c.AbortWithStatus(http.StatusInternalServerError)
				}
			}()
			c.Next()
		})
	}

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
	if err := discipline.Bootstrap(context.Background(), db, capabilityRegistry); err != nil {
		return nil, fmt.Errorf("seed built-in disciplines: %w", err)
	}
	transport, err := newMailTransport(cfg)
	if err != nil {
		return nil, err
	}
	tokens := auth.Authenticator(cfg, db)
	if err := auth.Register(r, cfg, db, store, transport, service, tokens); err != nil {
		return nil, err
	}
	checker := auth.Permissions(db)
	discipline.Register(r, discipline.Deps{
		DB:            db,
		Authenticator: tokens,
		Checker:       checker,
	})
	if err := ruleset.Register(r, ruleset.Deps{
		DB:              db,
		ModalityCatalog: disciplineAdapter.NewModalityRepository(db),
		Catalog:         capabilityRegistry,
		Machines:        machines,
		Authenticator:   tokens,
		Checker:         checker,
	}); err != nil {
		return nil, fmt.Errorf("register ruleset routes: %w", err)
	}
	media, err := newMediaStore(cfg)
	if err != nil {
		return nil, err
	}
	library := mediasqlite.New(db)
	organization.Register(r, organization.Deps{
		DB:            db,
		Authenticator: tokens,
		Checker:       checker,
		Media:         media,
		Library:       library,
		MediaTTL:      cfg.MediaSignedURLTTL,
		MediaMaxBytes: cfg.MediaMaxBytes,
	})
	athlete.Register(r, athlete.Deps{
		DB:            db,
		Authenticator: tokens,
		Checker:       checker,
		Media:         media,
		Library:       library,
		MediaTTL:      cfg.MediaSignedURLTTL,
		MediaMaxBytes: cfg.MediaMaxBytes,
	})
	competition.Register(r, competition.Deps{
		DB:            db,
		Authenticator: tokens,
		Checker:       checker,
	})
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
func newIdempotencyService(cfg config.Config, reservations cache.IdempotencyStore, machines statemachine.Service) (*idempotency.Service, error) {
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

// newStateMachines builds the one state machine service of the process, over a
// registry holding both lifecycle definitions. The definitions are frozen, so
// the machines are stateless and safe to share between the idempotency
// service and the ruleset slice.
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

// cacheProbe adapts an optional cache store into a health probe. A deployment
// without a cache reports the service as disabled instead of down.
func cacheProbe(store cache.Store) func(context.Context) error {
	if store == nil {
		return nil
	}
	return store.Ping
}

// diskProbe adapts the GCP disk adapter into a health probe. A deployment
// without a configured endpoint reports the service as disabled instead of
// down.
func diskProbe(cfg config.Config) func(context.Context) error {
	if strings.TrimSpace(cfg.DiskEndpoint) == "" {
		return nil
	}
	m, err := gcp.New(gcp.Config{Endpoint: cfg.DiskEndpoint, Project: cfg.DiskProject})
	if err != nil {
		return nil
	}
	return func(ctx context.Context) error {
		_, err := m.List(ctx, "us-central1-a")
		return err
	}
}

// sentryProbe pings the Sentry-compatible endpoint (local GlitchTip or a
// configured host). An empty endpoint disables the probe.
func sentryProbe(cfg config.Config) func(context.Context) error {
	endpoint := strings.TrimSpace(cfg.SentryEndpoint)
	if endpoint == "" {
		return nil
	}
	url := strings.TrimRight(endpoint, "/") + "/"
	return func(ctx context.Context) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode >= http.StatusBadRequest {
			return fmt.Errorf("sentry: unexpected status %d", resp.StatusCode)
		}
		return nil
	}
}

// newMediaStore builds the private object store when a bucket is configured.
// Media is optional: an empty bucket leaves uploads disabled and photos empty.
func newMediaStore(cfg config.Config) (objectstore.Store, error) {
	if strings.TrimSpace(cfg.MediaBucket) == "" {
		return nil, nil
	}
	store, err := objectgcs.New(context.Background(), objectgcs.Config{
		Bucket:          cfg.MediaBucket,
		CredentialsFile: cfg.MediaCredentialsFile,
		Endpoint:        cfg.MediaEndpoint,
	})
	if err != nil {
		return nil, fmt.Errorf("object storage: %w", err)
	}
	return store, nil
}
