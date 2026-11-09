package adapter

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
)

// TestAdminUsersEnforcesRole covers the whole role flow: a fresh account is a
// regular user, the admin route denies it, a live role change applies without a
// new login, and the listing never exposes password hashes.
func TestAdminUsersEnforcesRole(t *testing.T) {
	router := newTestRouter(t)
	for _, body := range []string{
		registerDocument("ada@example.com", "Ada", "supersecret"),
		registerDocument("grace@example.com", "Grace", "supersecret"),
	} {
		if rec := doRequest(t, router, http.MethodPost, "/api/auth/register", body, ""); rec.Code != http.StatusCreated {
			t.Fatalf("register status = %d, want %d (body %s)", rec.Code, http.StatusCreated, rec.Body)
		}
	}

	access := loginAccessToken(t, router, "ada@example.com", "supersecret")

	rec := doRequest(t, router, http.MethodGet, "/api/admin/users", "", access)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("user status = %d, want %d (body %s)", rec.Code, http.StatusForbidden, rec.Body)
	}
	if document := decodeErrors(t, rec); len(document.Errors) != 1 || document.Errors[0].Code != "forbidden" {
		t.Fatalf("errors = %+v, want forbidden", document.Errors)
	}

	// Roles and permissions are read from the database on every request, so the
	// token issued before the promotion keeps working.
	admin, err := router.roles.ByName(context.Background(), domain.RoleAdminName)
	if err != nil {
		t.Fatalf("RoleByName() error = %v", err)
	}
	user, err := router.users.ByEmail(context.Background(), "ada@example.com")
	if err != nil {
		t.Fatalf("ByEmail() error = %v", err)
	}
	if err := router.access.AddRole(context.Background(), user.ID, admin.ID); err != nil {
		t.Fatalf("AddRole() error = %v", err)
	}

	rec = doRequest(t, router, http.MethodGet, "/api/admin/users", "", access)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body)
	}

	var document struct {
		Data []struct {
			Type       string         `json:"type"`
			ID         string         `json:"id"`
			Attributes map[string]any `json:"attributes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(document.Data) != 2 {
		t.Fatalf("accounts = %d, want 2", len(document.Data))
	}
	for _, account := range document.Data {
		for _, secret := range []string{"password", "password_hash"} {
			if _, ok := account.Attributes[secret]; ok {
				t.Errorf("listing exposes %q", secret)
			}
		}
	}
}

func TestAdminUsersRequiresToken(t *testing.T) {
	rec := doRequest(t, newTestRouter(t), http.MethodGet, "/api/admin/users", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
