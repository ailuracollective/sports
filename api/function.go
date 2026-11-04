// Package function is the composition root for the Cloud Run functions: it
// wires the shared HTTP layer with every feature and registers the handlers.
package function

import (
	"log"

	"github.com/GoogleCloudPlatform/functions-framework-go/functions"
	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/docs"
	"github.com/ailuracollective/sports/api/internal/health"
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

// router assembles the app: shared middleware plus each feature's routes.
func router() (*gin.Engine, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	r := web.New(cfg)
	docs.Register(r)
	health.Register(r)
	return r, nil
}
