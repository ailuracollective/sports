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

type fakePermissionChecker struct {
	allowed    bool
	err        error
	checkedFor []string
	asked      []string
}

func (f *fakePermissionChecker) HasPermission(_ context.Context, userID, permission string) (bool, error) {
	f.checkedFor = append(f.checkedFor, userID)
	f.asked = append(f.asked, permission)
	return f.allowed, f.err
}

type permissionErrorDocument struct {
	Errors []struct {
		Code string `json:"code"`
	} `json:"errors"`
}

func newPermissionRouter(checker PermissionChecker, subject *Subject) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if subject != nil {
			c.Set(subjectKey, *subject)
		}
		c.Next()
	})
	r.GET("/api/admin/users", RequirePermission(checker, "users.list"), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	return r
}

func TestRequirePermissionAllows(t *testing.T) {
	checker := &fakePermissionChecker{allowed: true}
	r := newPermissionRouter(checker, &Subject{ID: "user-1"})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/users", nil))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if len(checker.checkedFor) != 1 || checker.checkedFor[0] != "user-1" {
		t.Errorf("checked accounts = %v, want [user-1]", checker.checkedFor)
	}
	if len(checker.asked) != 1 || checker.asked[0] != "users.list" {
		t.Errorf("checked permissions = %v, want [users.list]", checker.asked)
	}
}

func TestRequirePermissionCoversCatalogPermissions(t *testing.T) {
	for _, permission := range []string{"disciplines.read", "modalities.create", "capabilities.read", "rulesets.publish"} {
		checker := &fakePermissionChecker{allowed: true}
		gin.SetMode(gin.TestMode)
		r := gin.New()
		r.Use(func(c *gin.Context) {
			c.Set(subjectKey, Subject{ID: "user-1"})
			c.Next()
		})
		r.GET("/api/admin/catalog", RequirePermission(checker, permission), func(c *gin.Context) {
			c.Status(http.StatusNoContent)
		})

		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/catalog", nil))
		if rec.Code != http.StatusNoContent {
			t.Errorf("%s: status = %d, want %d", permission, rec.Code, http.StatusNoContent)
		}
		if len(checker.asked) != 1 || checker.asked[0] != permission {
			t.Errorf("%s: checked = %v, want [%s]", permission, checker.asked, permission)
		}
	}
}

func TestRequirePermissionDenies(t *testing.T) {
	r := newPermissionRouter(&fakePermissionChecker{allowed: false}, &Subject{ID: "user-1"})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/users", nil))

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
	var body permissionErrorDocument
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(body.Errors) != 1 || body.Errors[0].Code != "forbidden" {
		t.Fatalf("errors = %+v, want code forbidden", body.Errors)
	}
}

func TestRequirePermissionRejectsMissingSubject(t *testing.T) {
	r := newPermissionRouter(&fakePermissionChecker{allowed: true}, nil)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/users", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestRequirePermissionRejectsDeletedAccount(t *testing.T) {
	r := newPermissionRouter(&fakePermissionChecker{err: apperr.ErrNotFound}, &Subject{ID: "user-1"})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/users", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if rec.Header().Get("WWW-Authenticate") == "" {
		t.Error("WWW-Authenticate header is empty")
	}
}

func TestRequirePermissionReturns500WhenCheckFails(t *testing.T) {
	r := newPermissionRouter(&fakePermissionChecker{err: errors.New("database is down")}, &Subject{ID: "user-1"})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/users", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}
