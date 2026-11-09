// Package function is the composition root for the Cloud Run functions: it
// wires the shared HTTP layer with every feature and registers the handlers.
// The entry point stays thin on purpose: app.go assembles the HTTP app and
// infra.go owns the process-wide singletons.
package function

import (
	"fmt"
	"log"

	"github.com/GoogleCloudPlatform/functions-framework-go/functions"
	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/config"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

func init() {
	r, err := router()
	if err != nil {
		log.Fatalf("sports api: %v", err)
	}
	functions.HTTP("Health", r.ServeHTTP)
}

// router assembles the app: shared middleware plus each feature's routes. It
// builds the shared dependencies once and hands them to the steps that need
// them, so each composition path sees the same state machines and registry.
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
	machines, err := newStateMachines()
	if err != nil {
		return nil, err
	}
	service, err := newIdempotencyService(cfg, reservations, machines)
	if err != nil {
		return nil, err
	}

	return buildRouter(cfg, logger, db, appCache, service, machines)
}
