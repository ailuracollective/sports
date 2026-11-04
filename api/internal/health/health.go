// Package health is the feature slice for the API health check.
package health

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/web"
)

// Health is the health check resource. The tags describe its JSON:API shape: a
// singleton of type "health" identified as "status".
type Health struct {
	ID     string `jsonapi:"primary,health"`
	Status string `jsonapi:"attribute" json:"status"`
}

// Register mounts the health routes on r.
func Register(r *gin.Engine) {
	r.GET("/api/health", handle)
}

func handle(c *gin.Context) {
	web.JSONAPI(c, http.StatusOK, Health{ID: "status", Status: "ok"})
}
