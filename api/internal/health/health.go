// Package health is the feature slice for the API health check.
package health

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// Health is the health check resource.
type Health struct {
	Status string `json:"status"`
}

// GetID implements jsonapi.MarshalIdentifier.
func (Health) GetID() string { return "status" }

// GetName implements jsonapi.EntityNamer.
func (Health) GetName() string { return "health" }

// Register mounts the health routes on r.
func Register(r *gin.Engine) {
	r.GET("/api/health", handle)
}

func handle(c *gin.Context) {
	web.JSONAPI(c, http.StatusOK, Health{Status: "ok"})
}
