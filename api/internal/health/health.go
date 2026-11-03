// Package health is the feature slice for the API health check.
package health

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Register mounts the health routes on r.
func Register(r *gin.Engine) {
	r.GET("/api/health", handle)
}

func handle(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
