// Package health is the feature slice for the API health check.
package health

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// probeTimeout bounds each dependency check so a stuck service fails fast
// instead of hanging the readiness response.
const probeTimeout = 2 * time.Second

// Availability values reported per service. They are the only vocabulary the
// endpoint exposes: no host, credential, driver or error text ever leaves it.
const (
	StatusUp         = "up"
	StatusDown       = "down"
	StatusDisabled   = "disabled"
	StatusConfigured = "configured"
)

// Service is the availability of one dependency.
type Service struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// Health is the health check resource. The tags describe its JSON:API shape: a
// singleton of type "health" identified as "status".
type Health struct {
	ID       string    `jsonapi:"primary,health"`
	Status   string    `jsonapi:"attribute" json:"status"`
	Services []Service `jsonapi:"attribute" json:"services"`
}

// Deps are the probes behind the endpoint. A nil probe means the dependency is
// not part of this deployment and is reported as disabled. Mail is reported as
// configured/disabled based on configuration (it is asynchronous). Disk and
// Sentry are probed when a backend is wired in.
type Deps struct {
	Database       func(context.Context) error
	Cache          func(context.Context) error
	MailConfigured bool
	Disk           func(context.Context) error
	Sentry         func(context.Context) error
}

// Register mounts the health routes on r.
func Register(r *gin.Engine, deps Deps) {
	r.GET("/api/health", handle(deps))
}

func handle(deps Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		database := StatusDown
		if probe(c.Request.Context(), deps.Database) {
			database = StatusUp
		}

		cache := StatusDisabled
		if deps.Cache != nil {
			cache = StatusDown
			if probe(c.Request.Context(), deps.Cache) {
				cache = StatusUp
			}
		}

		mail := StatusDisabled
		if deps.MailConfigured {
			mail = StatusConfigured
		}

		disk := StatusDisabled
		if deps.Disk != nil {
			disk = StatusDown
			if probe(c.Request.Context(), deps.Disk) {
				disk = StatusUp
			}
		}

		sentry := StatusDisabled
		if deps.Sentry != nil {
			sentry = StatusDown
			if probe(c.Request.Context(), deps.Sentry) {
				sentry = StatusUp
			}
		}

		status := "ok"
		code := http.StatusOK
		switch {
		case database != StatusUp:
			// The database is the only service the API cannot work without.
			status = "down"
			code = http.StatusServiceUnavailable
		case cache == StatusDown:
			// The cache fails open, so the API still answers, slower.
			status = "degraded"
		}

		web.JSONAPI(c, code, Health{
			ID:     "status",
			Status: status,
			Services: []Service{
				{Name: "database", Status: database},
				{Name: "cache", Status: cache},
				{Name: "mail", Status: mail},
				{Name: "disk", Status: disk},
				{Name: "sentry", Status: sentry},
			},
		})
	}
}

// probe runs one check with its own timeout. A missing probe counts as healthy
// so a deployment without that dependency is not reported as broken.
func probe(ctx context.Context, check func(context.Context) error) bool {
	if check == nil {
		return true
	}
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	return check(ctx) == nil
}
