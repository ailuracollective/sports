package function

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestHealth covers the assembled app: composition root, middleware and route.
func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	router().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got, want := rec.Header().Get("Content-Type"), "application/vnd.api+json"; got != want {
		t.Fatalf("Content-Type = %q, want %q", got, want)
	}

	var body struct {
		Data struct {
			Type       string            `json:"type"`
			ID         string            `json:"id"`
			Attributes map[string]string `json:"attributes"`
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
	if body.Data.Attributes["status"] != "ok" {
		t.Fatalf("status field = %q, want %q", body.Data.Attributes["status"], "ok")
	}
}

func TestHealthNotFound(t *testing.T) {
	rec := httptest.NewRecorder()
	router().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nope", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
