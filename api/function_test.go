package function

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/docs"
	"github.com/ailuracollective/sports/api/internal/platform/config"
)

// ginPathParam rewrites Gin's :id parameters to the OpenAPI {id} templating.
var ginPathParam = regexp.MustCompile(`:([A-Za-z_][A-Za-z0-9_]*)`)

// newRouter builds the app for a test, failing when the configuration is invalid.
func newRouter(t *testing.T) *gin.Engine {
	t.Helper()
	r, err := router()
	if err != nil {
		t.Fatalf("router() error = %v", err)
	}
	return r
}

// TestCacheWiring covers the composition root building the process-wide cache
// once. Opening a Valkey store is lazy, so this must not need a server.
func TestCacheWiring(t *testing.T) {
	newRouter(t)
	if appCache == nil {
		t.Fatal("appCache = nil, want the process-wide cache store")
	}
}

// TestMigrationsCoverEverySlice covers the composition root merging the feature
// and outbox migrations into the set applied at startup.
func TestMigrationsCoverEverySlice(t *testing.T) {
	migrations, err := allMigrations()
	if err != nil {
		t.Fatalf("allMigrations() error = %v", err)
	}
	names := make(map[string]bool, len(migrations.Sorted()))
	for _, migration := range migrations.Sorted() {
		names[migration.Name] = true
	}
	for _, want := range []string{
		"20260101000000",
		"20260108000000",
		"20260109000000",
		"20260110000000",
		"20260111000000",
		"20260114000000",
		"20260115000000",
		"20260116000000",
		"20260117000000",
		"20260118000000",
		"20260119000000",
		"20260120000000",
		"20260121000000",
		"20260122000000",
		"20260123000000",
		"20260124000000",
		"20260125000000",
		"20260126000000",
		"20260127000000",
	} {
		if !names[want] {
			t.Errorf("migrations are missing %q", want)
		}
	}
}

// TestNewMailTransportPicksTheAdapter covers the MAIL_ADAPTER selection: the
// default is the logger adapter, the development delivery; "smtp" needs a host,
// which smtp.New validates; anything else stops startup.
func TestNewMailTransportPicksTheAdapter(t *testing.T) {
	cases := []struct {
		name    string
		adapter string
		host    string
		port    int
		want    string
		wantErr string
	}{
		{name: "logger", adapter: "logger", want: "*logger.Transport"},
		{name: "smtp", adapter: "smtp", host: "smtp.example.com", port: 587, want: "*smtp.Transport"},
		{name: "smtp without a host", adapter: "smtp", wantErr: "host is required"},
		{name: "unknown adapter", adapter: "carrier-pigeon", wantErr: "neither \"smtp\" nor \"logger\""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			transport, err := newMailTransport(config.Config{MailAdapter: tc.adapter, SMTPHost: tc.host, SMTPPort: tc.port})
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("newMailTransport() error = %v, want it to mention %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("newMailTransport() error = %v", err)
			}
			if got := fmt.Sprintf("%T", transport); got != tc.want {
				t.Errorf("newMailTransport() = %s, want %s", got, tc.want)
			}
		})
	}
}

// TestHealth covers the assembled app: composition root, middleware and route.
func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	newRouter(t).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got, want := rec.Header().Get("Content-Type"), "application/vnd.api+json"; got != want {
		t.Fatalf("Content-Type = %q, want %q", got, want)
	}

	var body struct {
		Data struct {
			Type       string `json:"type"`
			ID         string `json:"id"`
			Attributes struct {
				Status   string `json:"status"`
				Services []struct {
					Name   string `json:"name"`
					Status string `json:"status"`
				} `json:"services"`
			} `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if body.Data.Type != "health" {
		t.Fatalf("type = %q, want %q", body.Data.Type, "health")
	}
	if body.Data.ID != "status" {
		t.Fatalf("id = %q, want %q", body.Data.ID, "status")
	}
	if body.Data.Attributes.Status != "ok" {
		t.Fatalf("status field = %q, want %q", body.Data.Attributes.Status, "ok")
	}
}

// TestDocsRoutes covers the documentation slice wiring in the composition root.
func TestDocsRoutes(t *testing.T) {
	for _, path := range []string{"/api/docs", "/api/openapi.yaml"} {
		rec := httptest.NewRecorder()
		newRouter(t).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want %d", path, rec.Code, http.StatusOK)
		}
	}
}

// TestAuthMeRequiresToken covers the protected route wiring in the composition
// root: the middleware rejects the request before any database lookup.
func TestAuthMeRequiresToken(t *testing.T) {
	rec := httptest.NewRecorder()
	newRouter(t).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/auth/me", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if got := rec.Header().Get("WWW-Authenticate"); got == "" {
		t.Error("WWW-Authenticate header is empty")
	}
}

// TestSpecCoversRoutes keeps the hand-maintained OpenAPI document in sync with
// the routes the app actually serves. The documentation routes are tooling, not
// part of the contract, so they are excluded.
func TestSpecCoversRoutes(t *testing.T) {
	spec := string(docs.Spec())
	tooling := map[string]bool{"/api/docs": true, "/api/openapi.yaml": true}

	for _, route := range newRouter(t).Routes() {
		if !strings.HasPrefix(route.Path, "/api/") || tooling[route.Path] {
			continue
		}
		if !strings.Contains(spec, "\n  "+ginPathParam.ReplaceAllString(route.Path, "{$1}")+":\n") {
			t.Errorf("%s %s is missing from internal/docs/openapi.yaml", route.Method, route.Path)
		}
	}
}

// TestMailWorkerRouteIsAbsentWithoutToken covers the secure default: an unset
// MAIL_WORKER_TOKEN mounts no worker endpoint at all.
func TestMailWorkerRouteIsAbsentWithoutToken(t *testing.T) {
	t.Setenv("MAIL_WORKER_TOKEN", "")
	rec := httptest.NewRecorder()
	newRouter(t).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/internal/mail/process", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d without a configured token", rec.Code, http.StatusNotFound)
	}
}

// TestMailWorkerRouteRequiresTheToken covers the protected invocation: the
// endpoint exists only with a configured token and rejects a request without
// it before the worker touches the database.
func TestMailWorkerRouteRequiresTheToken(t *testing.T) {
	t.Setenv("MAIL_WORKER_TOKEN", strings.Repeat("w", 32))
	rec := httptest.NewRecorder()
	newRouter(t).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/internal/mail/process", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

// TestMailWorkerRejectsAShortToken covers the startup validation of the shared
// secret instead of silently accepting a weak one.
func TestMailWorkerRejectsAShortToken(t *testing.T) {
	t.Setenv("MAIL_WORKER_TOKEN", "too-short")
	if _, err := router(); err == nil {
		t.Fatal("router() error = nil, want the short MAIL_WORKER_TOKEN to fail startup")
	}
}
