package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/config"
)

// newRouter mirrors the real app: a feature route behind the shared middleware.
func newRouter(cfg config.Config) *gin.Engine {
	r := New(cfg)
	r.GET("/api/health", func(c *gin.Context) { c.Status(http.StatusOK) })
	return r
}

func TestUnknownRoute(t *testing.T) {
	rec := httptest.NewRecorder()
	New(config.Config{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nope", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

// TestRecovery checks that a panicking handler becomes a 500, as Gin's
// Recovery middleware recommends for production.
func TestRecovery(t *testing.T) {
	r := New(config.Config{})
	r.GET("/panic", func(*gin.Context) { panic("boom") })

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panic", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestCORSFromConfig(t *testing.T) {
	cfg := config.Config{
		AllowedOrigins: []string{"https://example.com"},
		AllowedMethods: []string{"GET"},
		AllowedHeaders: []string{"X-Token"},
	}

	req := httptest.NewRequest(http.MethodGet, "https://api.test/api/health", nil)
	req.Header.Set("Origin", "https://example.com")
	rec := httptest.NewRecorder()
	newRouter(cfg).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	want := map[string]string{
		"Access-Control-Allow-Origin":      "https://example.com",
		"Access-Control-Allow-Credentials": "true",
		"Access-Control-Expose-Headers":    "Content-Length,Location",
		"Vary":                             "Origin",
	}
	for header, value := range want {
		if got := rec.Header().Get(header); got != value {
			t.Errorf("%s = %q, want %q", header, got, value)
		}
	}
}

func TestCORSPreflight(t *testing.T) {
	cfg := config.Config{
		AllowedOrigins: []string{"https://example.com"},
		AllowedMethods: []string{"GET", "POST"},
		AllowedHeaders: []string{"Content-Type", "Authorization"},
	}

	req := httptest.NewRequest(http.MethodOptions, "https://api.test/api/health", nil)
	req.Header.Set("Origin", "https://example.com")
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec := httptest.NewRecorder()
	newRouter(cfg).ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}

	want := map[string]string{
		"Access-Control-Allow-Origin":  "https://example.com",
		"Access-Control-Allow-Methods": "GET,POST",
		"Access-Control-Allow-Headers": "Content-Type,Authorization",
		"Access-Control-Max-Age":       "43200",
	}
	for header, value := range want {
		if got := rec.Header().Get(header); got != value {
			t.Errorf("%s = %q, want %q", header, got, value)
		}
	}
}

func TestCORSRejectsUnknownOrigin(t *testing.T) {
	cfg := config.Config{AllowedOrigins: []string{"https://example.com"}}

	req := httptest.NewRequest(http.MethodGet, "https://api.test/api/health", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	newRouter(cfg).ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
}

func TestCORSAllowsAnyOriginByDefault(t *testing.T) {
	cfg := config.Config{}

	req := httptest.NewRequest(http.MethodGet, "https://api.test/api/health", nil)
	req.Header.Set("Origin", "https://anything.example")
	rec := httptest.NewRecorder()
	newRouter(cfg).ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, "*")
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "" {
		t.Errorf("Access-Control-Allow-Credentials = %q, want empty with wildcard", got)
	}
}

// TestCORSPreflightAllowsWrites checks the methods the JSON:API slice uses.
func TestCORSPreflightAllowsWrites(t *testing.T) {
	cfg := config.Config{
		AllowedOrigins: []string{"https://example.com"},
		AllowedMethods: []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "Authorization"},
	}

	for _, method := range []string{http.MethodPatch, http.MethodDelete} {
		request := httptest.NewRequest(http.MethodOptions, "https://api.test/api/teams/1", nil)
		request.Header.Set("Origin", "https://example.com")
		request.Header.Set("Access-Control-Request-Method", method)
		rec := httptest.NewRecorder()
		newRouter(cfg).ServeHTTP(rec, request)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("%s preflight = %d, want 204", method, rec.Code)
		}
		if allowed := rec.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(allowed, method) {
			t.Errorf("Allow-Methods = %q, want %s", allowed, method)
		}
	}
}
