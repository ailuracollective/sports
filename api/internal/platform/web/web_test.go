package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"github.com/ailuracollective/sports/api/internal/platform/config"
)

// mustNew builds the shared router, failing the test on invalid configuration.
func mustNew(t *testing.T, cfg config.Config) *gin.Engine {
	t.Helper()
	r, err := New(cfg, zerolog.Nop())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return r
}

// newRouter mirrors the real app: a feature route behind the shared middleware.
func newRouter(t *testing.T, cfg config.Config) *gin.Engine {
	t.Helper()
	r := mustNew(t, cfg)
	r.GET("/api/health", func(c *gin.Context) { c.Status(http.StatusOK) })
	return r
}

func TestUnknownRoute(t *testing.T) {
	rec := httptest.NewRecorder()
	mustNew(t, config.Config{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nope", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if got := rec.Header().Get("Content-Type"); got != MediaType {
		t.Errorf("Content-Type = %q, want JSON:API %q", got, MediaType)
	}
	var body struct {
		Errors []struct {
			Code string `json:"code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body.Errors) != 1 || body.Errors[0].Code != "not_found" {
		t.Errorf("body = %s, want a JSON:API not_found error document", rec.Body.String())
	}
}

// TestRecovery checks that a panicking handler becomes a 500, as Gin's
// Recovery middleware recommends for production.
func TestRecovery(t *testing.T) {
	r := mustNew(t, config.Config{})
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
	newRouter(t, cfg).ServeHTTP(rec, req)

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
	newRouter(t, cfg).ServeHTTP(rec, req)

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
	newRouter(t, cfg).ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
}

func TestCORSAllowsAnyOriginByDefault(t *testing.T) {
	cfg := config.Config{}

	req := httptest.NewRequest(http.MethodGet, "https://api.test/api/health", nil)
	req.Header.Set("Origin", "https://anything.example")
	rec := httptest.NewRecorder()
	newRouter(t, cfg).ServeHTTP(rec, req)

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
		newRouter(t, cfg).ServeHTTP(rec, request)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("%s preflight = %d, want 204", method, rec.Code)
		}
		if allowed := rec.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(allowed, method) {
			t.Errorf("Allow-Methods = %q, want %s", allowed, method)
		}
	}
}

// TestTrustedProxies verifies that forwarding headers only set the client
// address when the direct peer is a configured proxy.
func TestTrustedProxies(t *testing.T) {
	router := mustNew(t, config.Config{TrustedProxies: []string{"10.0.0.0/8"}})
	router.GET("/ip", func(c *gin.Context) { c.String(http.StatusOK, c.ClientIP()) })

	tests := []struct {
		name      string
		remote    string
		forwarded string
		want      string
	}{
		{
			name: "trusted peer", remote: "10.1.2.3:1234",
			forwarded: "203.0.113.9", want: "203.0.113.9",
		},
		{
			name: "untrusted peer", remote: "192.0.2.1:1234",
			forwarded: "203.0.113.9", want: "192.0.2.1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/ip", nil)
			req.RemoteAddr = tt.remote
			req.Header.Set("X-Forwarded-For", tt.forwarded)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			if got := rec.Body.String(); got != tt.want {
				t.Errorf("ClientIP = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewRejectsInvalidTrustedProxies(t *testing.T) {
	if _, err := New(config.Config{TrustedProxies: []string{"not-a-proxy"}}, zerolog.Nop()); err == nil {
		t.Fatal("New() error = nil, want an error for an invalid proxy")
	}
}
