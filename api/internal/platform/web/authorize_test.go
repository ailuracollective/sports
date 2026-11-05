package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

type staticRoles struct {
	role     string
	err      error
	resolved []string
}

func (s *staticRoles) Role(_ context.Context, userID string) (string, error) {
	s.resolved = append(s.resolved, userID)
	return s.role, s.err
}

type staticAuthorizer struct {
	allowed bool
	err     error
	calls   []string
}

func (s *staticAuthorizer) Authorize(role, object, action string) (bool, error) {
	s.calls = append(s.calls, role+" "+action+" "+object)
	return s.allowed, s.err
}

type authorizeErrorDocument struct {
	Errors []struct {
		Code string `json:"code"`
	} `json:"errors"`
}

// newAuthorizeRouter mounts Authorize behind a middleware that injects a
// subject, mimicking RequireAuth without a token.
func newAuthorizeRouter(roles RoleResolver, authorizer Authorizer, subject *Subject) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if subject != nil {
			c.Set(subjectKey, *subject)
		}
		c.Next()
	})
	r.GET("/api/admin/users", Authorize(roles, authorizer), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	return r
}

func TestAuthorizeAllowsRole(t *testing.T) {
	roles := &staticRoles{role: "admin"}
	authorizer := &staticAuthorizer{allowed: true}
	r := newAuthorizeRouter(roles, authorizer, &Subject{ID: "user-1"})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/users", nil))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if len(roles.resolved) != 1 || roles.resolved[0] != "user-1" {
		t.Errorf("resolved roles for %v, want [user-1]", roles.resolved)
	}
	if len(authorizer.calls) != 1 || authorizer.calls[0] != "admin GET /api/admin/users" {
		t.Errorf("authorize calls = %v, want admin GET /api/admin/users", authorizer.calls)
	}
}

func TestAuthorizeDeniesRole(t *testing.T) {
	r := newAuthorizeRouter(&staticRoles{role: "user"}, &staticAuthorizer{allowed: false}, &Subject{ID: "user-1"})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/users", nil))

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
	var body authorizeErrorDocument
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(body.Errors) != 1 || body.Errors[0].Code != "forbidden" {
		t.Fatalf("errors = %+v, want code forbidden", body.Errors)
	}
}

func TestAuthorizeRejectsMissingSubject(t *testing.T) {
	r := newAuthorizeRouter(&staticRoles{role: "admin"}, &staticAuthorizer{allowed: true}, nil)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/users", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestAuthorizeReturns500WhenRoleLookupFails(t *testing.T) {
	r := newAuthorizeRouter(&staticRoles{err: errors.New("database is down")}, &staticAuthorizer{allowed: true}, &Subject{ID: "user-1"})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/users", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestAuthorizeRejectsTokenForDeletedAccount(t *testing.T) {
	r := newAuthorizeRouter(&staticRoles{err: apperr.ErrNotFound}, &staticAuthorizer{allowed: true}, &Subject{ID: "user-1"})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/users", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if rec.Header().Get("WWW-Authenticate") == "" {
		t.Error("WWW-Authenticate header is empty")
	}
}

func TestAuthorizeReturns500WhenDecisionFails(t *testing.T) {
	r := newAuthorizeRouter(&staticRoles{role: "user"}, &staticAuthorizer{err: errors.New("bad matcher")}, &Subject{ID: "user-1"})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/users", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestRoleFromReturnsStoredRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Set(roleKey, "admin")

	role, ok := RoleFrom(c)
	if !ok || role != "admin" {
		t.Fatalf("RoleFrom() = %q, %v; want admin, true", role, ok)
	}
}
