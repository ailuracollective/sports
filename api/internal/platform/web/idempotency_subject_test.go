package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/idempotency"
)

func TestIdempotentUsesAuthenticatedSubjectAsActor(t *testing.T) {
	service := newIdempotencyService(t, newReservationStore(), idempotency.Options{})
	var calls atomic.Int32
	middleware, err := Idempotent(service, IdempotencyConfig{Scope: "teams.create"})
	if err != nil {
		t.Fatalf("build middleware: %v", err)
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/teams", RequireAuth(tokenAuthenticator{}), middleware, func(c *gin.Context) {
		calls.Add(1)
		c.Data(http.StatusCreated, MediaType, []byte(`{"data":{}}`))
	})

	// The same key under another actor is an independent request.
	first := authorizedRequest(r, "token-1", "key")
	second := authorizedRequest(r, "token-2", "key")
	if first.Code != http.StatusCreated || second.Code != http.StatusCreated {
		t.Fatalf("statuses = %d and %d, want %d for both", first.Code, second.Code, http.StatusCreated)
	}
	if calls.Load() != 2 {
		t.Fatalf("handler calls = %d, want 2", calls.Load())
	}

	// The same actor and key replay without running the handler again.
	replay := authorizedRequest(r, "token-1", "key")
	if replay.Code != http.StatusCreated {
		t.Fatalf("replay status = %d, want %d", replay.Code, http.StatusCreated)
	}
	if calls.Load() != 2 {
		t.Errorf("handler calls after replay = %d, want 2", calls.Load())
	}
}

func TestIdempotentFailsClosedWithoutSubject(t *testing.T) {
	service := newIdempotencyService(t, newReservationStore(), idempotency.Options{})
	var calls atomic.Int32
	middleware, err := Idempotent(service, IdempotencyConfig{Scope: "teams.create"})
	if err != nil {
		t.Fatalf("build middleware: %v", err)
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/teams", middleware, func(c *gin.Context) {
		calls.Add(1)
		c.Status(http.StatusNoContent)
	})

	rec := idempotentRequest(r, "key", `{}`)

	assertIdempotencyError(t, rec, http.StatusInternalServerError, "internal_error")
	if calls.Load() != 0 {
		t.Errorf("handler calls = %d, want 0", calls.Load())
	}
}

func TestIdempotentScopesKeysByCanonicalRoute(t *testing.T) {
	service := newIdempotencyService(t, newReservationStore(), idempotency.Options{})
	var calls atomic.Int32
	handler := func(c *gin.Context) {
		calls.Add(1)
		c.Data(http.StatusCreated, MediaType, []byte(`{"data":{}}`))
	}
	middleware, err := Idempotent(service, IdempotencyConfig{
		Scope: "teams.write",
		Actor: func(*gin.Context) (string, bool) { return "user-1", true },
	})
	if err != nil {
		t.Fatalf("build middleware: %v", err)
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/one", middleware, handler)
	r.POST("/api/two", middleware, handler)

	if first := requestTo(r, http.MethodPost, "/api/one", "key", `{}`); first.Code != http.StatusCreated {
		t.Fatalf("first status = %d, want %d", first.Code, http.StatusCreated)
	}
	second := requestTo(r, http.MethodPost, "/api/two", "key", `{}`)

	// Same scope, actor and key, but a different canonical route is a different
	// request content, so the key cannot replay across endpoints.
	assertIdempotencyError(t, second, http.StatusUnprocessableEntity, "idempotency_key_reused")
	if calls.Load() != 1 {
		t.Errorf("handler calls = %d, want 1", calls.Load())
	}
}

func TestIdempotentLeavesUnprotectedRoutesAlone(t *testing.T) {
	var calls atomic.Int32
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/plain", func(c *gin.Context) {
		calls.Add(1)
		c.Data(http.StatusCreated, MediaType, []byte(`{"data":{}}`))
	})

	rec := requestTo(r, http.MethodPost, "/api/plain", "", `{}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if calls.Load() != 1 {
		t.Errorf("handler calls = %d, want 1", calls.Load())
	}
}

// tokenAuthenticator maps the token to the subject id so a test can switch
// actors.
type tokenAuthenticator struct{}

func (tokenAuthenticator) Authenticate(_ context.Context, token string) (Subject, error) {
	return Subject{ID: token}, nil
}

// authorizedRequest sends a request with a bearer token and an idempotency key.
func authorizedRequest(r http.Handler, token, key string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/teams", strings.NewReader(`{"data":{}}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set(IdempotencyKeyHeader, key)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}
