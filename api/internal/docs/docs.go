// Package docs publishes the API contract: the embedded OpenAPI document and
// the Scalar reference that renders it.
package docs

import (
	_ "embed"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// openAPISpec is the API contract served to clients and tooling.
//
//go:embed openapi.yaml
var openAPISpec []byte

// scalarVersion pins the Scalar API Reference bundle so the page keeps working
// even when a later release changes its output. Bump it deliberately.
const scalarVersion = "1.76.4"

// Register mounts the reference UI and the OpenAPI document on r.
func Register(r *gin.Engine) {
	r.GET("/api/docs", handleUI)
	r.GET("/api/openapi.yaml", handleSpec)
}

// Spec returns the embedded OpenAPI document.
func Spec() []byte { return openAPISpec }

func handleUI(c *gin.Context) {
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(fmt.Sprintf(page, scalarVersion)))
}

func handleSpec(c *gin.Context) {
	c.Data(http.StatusOK, "application/yaml; charset=utf-8", openAPISpec)
}

// page mounts Scalar in a full-page container. The document URL is relative so
// the reference follows whatever host serves it, including Cloud Run.
const page = `<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>Sports API reference</title>
  </head>
  <body>
    <div id="app"></div>
    <noscript>
      JavaScript is required for the interactive reference. The OpenAPI
      document is available at <a href="/api/openapi.yaml">/api/openapi.yaml</a>.
    </noscript>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference@%s/dist/browser/standalone.js"></script>
    <script>
      Scalar.createApiReference('#app', {
        url: '/api/openapi.yaml',
        theme: 'default',
      })
    </script>
  </body>
</html>
`
