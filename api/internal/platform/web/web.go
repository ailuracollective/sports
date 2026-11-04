// Package web builds the HTTP layer shared by every API feature.
package web

import (
	"fmt"
	"slices"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/config"
)

// New returns the Gin engine with the shared middleware installed. It fails
// when a trusted proxy is not a valid IP address or CIDR.
func New(cfg config.Config) (*gin.Engine, error) {
	r := gin.New()
	// An empty list disables forwarding headers: ClientIP is the direct peer.
	// Only the configured proxies may set the client address.
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, fmt.Errorf("trusted proxies: %w", err)
	}
	r.Use(gin.Recovery())
	r.Use(cors.New(corsConfig(cfg)))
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
