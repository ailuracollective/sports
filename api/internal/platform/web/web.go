// Package web builds the HTTP layer shared by every API feature.
package web

import (
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"github.com/ailuracollective/sports/api/internal/platform/config"
)

// New returns the Gin engine with the shared middleware installed. It fails
// when a trusted proxy is not a valid IP address or CIDR.
//
// The logger comes from NewLogger so the composition root builds it once; pass
// zerolog.Nop() in tests that do not inspect output.
func New(cfg config.Config, logger zerolog.Logger) (*gin.Engine, error) {
	// Register the API's validator rules before any route can serve requests.
	if err := ConfigureValidator(); err != nil {
		return nil, fmt.Errorf("configure validator: %w", err)
	}

	r := gin.New()
	// An empty list disables forwarding headers: ClientIP is the direct peer.
	// Only the configured proxies may set the client address.
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, fmt.Errorf("trusted proxies: %w", err)
	}
	// RequestID runs first so the logger and the panic handler can correlate
	// every line with the same ID. Recovery stays inside the logger so a
	// recovered panic still produces the request line, at error level.
	r.Use(RequestID())
	r.Use(RequestLogger(logger))
	r.Use(Recovery(logger))
	r.Use(cors.New(corsConfig(cfg)))
	// Unknown routes answer the same JSON:API 404 as unknown resources
	// instead of Gin's plain-text default.
	r.NoRoute(func(c *gin.Context) {
		Error(c, http.StatusNotFound, "Resource not found.", "not_found")
	})
	return r, nil
}

// corsConfig builds the CORS policy. A wildcard or empty origin list allows any
// origin without credentials: browsers reject a wildcard origin combined with
// Access-Control-Allow-Credentials.
func corsConfig(cfg config.Config) cors.Config {
	out := cors.Config{
		AllowMethods:  cfg.AllowedMethods,
		AllowHeaders:  cfg.AllowedHeaders,
		ExposeHeaders: []string{"Content-Length", "Location"},
		MaxAge:        12 * time.Hour,
	}

	if len(cfg.AllowedOrigins) == 0 || slices.Contains(cfg.AllowedOrigins, "*") {
		out.AllowAllOrigins = true
		return out
	}

	out.AllowOrigins = cfg.AllowedOrigins
	out.AllowCredentials = true
	return out
}
