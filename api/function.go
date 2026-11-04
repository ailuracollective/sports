// Package function is the composition root for the Cloud Run functions: it
// wires the shared HTTP layer with every feature and registers the handlers.
package function

import (
	"github.com/GoogleCloudPlatform/functions-framework-go/functions"
	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/docs"
	"github.com/ailuracollective/sports/api/internal/health"
	"github.com/ailuracollective/sports/api/internal/platform/config"
	"github.com/ailuracollective/sports/api/internal/platform/web"
)

func init() {
	functions.HTTP("Health", router().ServeHTTP)
}

// router assembles the app: shared middleware plus each feature's routes.
func router() *gin.Engine {
	r := web.New(config.Load())
	docs.Register(r)
	health.Register(r)
	return r
}
