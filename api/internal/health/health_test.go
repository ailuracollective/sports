package health_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/health"
)

func TestHealthReportsServicesWithoutLeakingDetails(t *testing.T) {
	gin.SetMode(gin.TestMode)

	failing := func(context.Context) error { return errors.New("dial tcp 10.0.0.5:6379: connection refused") }
	working := func(context.Context) error { return nil }

	cases := []struct {
		name       string
		deps       health.Deps
		wantCode   int
		wantStatus string
		wantCache  string
		wantMail   string
	}{
		{
			name:       "everything up",
			deps:       health.Deps{Database: working, Cache: working, MailConfigured: true},
			wantCode:   http.StatusOK,
			wantStatus: "ok",
			wantCache:  health.StatusUp,
			wantMail:   health.StatusConfigured,
		},
		{
			name:       "cache down degrades",
			deps:       health.Deps{Database: working, Cache: failing},
			wantCode:   http.StatusOK,
			wantStatus: "degraded",
			wantCache:  health.StatusDown,
			wantMail:   health.StatusDisabled,
		},
		{
			name:       "database down is unavailable",
			deps:       health.Deps{Database: failing, Cache: working},
			wantCode:   http.StatusServiceUnavailable,
			wantStatus: "down",
			wantCache:  health.StatusUp,
			wantMail:   health.StatusDisabled,
		},
		{
			name:       "no cache configured",
			deps:       health.Deps{Database: working},
			wantCode:   http.StatusOK,
			wantStatus: "ok",
			wantCache:  health.StatusDisabled,
			wantMail:   health.StatusDisabled,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			health.Register(r, tc.deps)

			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))

			if rec.Code != tc.wantCode {
				t.Fatalf("status code = %d, want %d", rec.Code, tc.wantCode)
			}

			var body struct {
				Data struct {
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
				t.Fatalf("decode body: %v", err)
			}

			attributes := body.Data.Attributes
			if attributes.Status != tc.wantStatus {
				t.Errorf("status = %q, want %q", attributes.Status, tc.wantStatus)
			}

			statuses := make(map[string]string, len(attributes.Services))
			for _, service := range attributes.Services {
				statuses[service.Name] = service.Status
			}
			if statuses["cache"] != tc.wantCache {
				t.Errorf("cache = %q, want %q", statuses["cache"], tc.wantCache)
			}
			if statuses["mail"] != tc.wantMail {
				t.Errorf("mail = %q, want %q", statuses["mail"], tc.wantMail)
			}

			if strings.Contains(rec.Body.String(), "10.0.0.5") || strings.Contains(rec.Body.String(), "6379") {
				t.Error("response leaked dependency connection details")
			}
		})
	}
}
