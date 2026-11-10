package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
	"github.com/ailuracollective/sports/api/internal/platform/idempotency"
	"github.com/ailuracollective/sports/api/internal/platform/statemachine"
	"github.com/ailuracollective/sports/api/internal/platform/statemachine/looplab"
)

// reservationStore is an in-memory cache.IdempotencyStore with the same
// ownership and state rules as the Valkey adapter, plus an injectable claim
// failure.
type reservationStore struct {
	mu       sync.Mutex
	records  map[string]cache.IdempotencyRecord
	claimErr error
}

func newReservationStore() *reservationStore {
	return &reservationStore{records: make(map[string]cache.IdempotencyRecord)}
}

func (s *reservationStore) Claim(_ context.Context, key, owner, fingerprint string, _ time.Duration) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.claimErr != nil {
		return false, s.claimErr
	}
	if _, ok := s.records[key]; ok {
		return false, nil
	}
	s.records[key] = cache.IdempotencyRecord{
		State:       cache.IdempotencyProcessing,
		Owner:       owner,
		Fingerprint: fingerprint,
	}
	return true, nil
}

func (s *reservationStore) Renew(_ context.Context, key, owner string, _ time.Duration) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	record, ok := s.records[key]
	return ok && record.State == cache.IdempotencyProcessing && record.Owner == owner, nil
}

func (s *reservationStore) Read(_ context.Context, key string) (cache.IdempotencyRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	record, ok := s.records[key]
	if !ok {
		return cache.IdempotencyRecord{}, cache.ErrMiss
	}
	return record, nil
}

func (s *reservationStore) Complete(_ context.Context, key, owner string, response cache.IdempotencyRecord, _ time.Duration) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	record, ok := s.records[key]
	if !ok || record.State != cache.IdempotencyProcessing || record.Owner != owner {
		return false, nil
	}
	response.State = cache.IdempotencyCompleted
	response.Owner = owner
	response.Fingerprint = record.Fingerprint
	s.records[key] = response
	return true, nil
}

func (s *reservationStore) Release(_ context.Context, key, owner string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	record, ok := s.records[key]
	if !ok || record.State != cache.IdempotencyProcessing || record.Owner != owner {
		return false, nil
	}
	delete(s.records, key)
	return true, nil
}

func (s *reservationStore) stored() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.records)
}

// newIdempotencyService builds the real service on top of a reservation store
// and the frozen lifecycle definition.
func newIdempotencyService(t *testing.T, store cache.IdempotencyStore, options idempotency.Options) *idempotency.Service {
	t.Helper()
	registry := statemachine.NewRegistry()
	if err := registry.Register(idempotency.Definition()); err != nil {
		t.Fatalf("register definition: %v", err)
	}
	registry.Freeze()
	machines, err := looplab.NewService(registry)
	if err != nil {
		t.Fatalf("build state machine service: %v", err)
	}
	lifecycle, err := idempotency.NewLifecycle(machines)
	if err != nil {
		t.Fatalf("build lifecycle: %v", err)
	}
	service, err := idempotency.NewService(store, lifecycle, options)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	return service
}

// newIdempotentRouter mounts one POST route behind the middleware. Unless a
// test overrides them, the scope is teams.create and the actor is user-1.
func newIdempotentRouter(t *testing.T, service *idempotency.Service, handler gin.HandlerFunc, cfg IdempotencyConfig) *gin.Engine {
	t.Helper()
	if cfg.Scope == "" {
		cfg.Scope = "teams.create"
	}
	if cfg.Actor == nil {
		cfg.Actor = func(*gin.Context) (string, bool) { return "user-1", true }
	}
	middleware, err := Idempotent(service, cfg)
	if err != nil {
		t.Fatalf("build middleware: %v", err)
	}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/teams", middleware, handler)
	return r
}

// requestTo sends one request and returns its recorder. An empty key leaves the
// header out.
func requestTo(r http.Handler, method, path, key, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if key != "" {
		req.Header.Set(IdempotencyKeyHeader, key)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func idempotentRequest(r http.Handler, key, body string) *httptest.ResponseRecorder {
	return requestTo(r, http.MethodPost, "/api/teams", key, body)
}

// assertIdempotencyError checks the JSON:API error contract.
func assertIdempotencyError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, status, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); got != MediaType {
		t.Fatalf("Content-Type = %q, want %q", got, MediaType)
	}

	var document struct {
		Errors []struct {
			Status string `json:"status"`
			Code   string `json:"code"`
			Title  string `json:"title"`
			Detail string `json:"detail"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(document.Errors) != 1 {
		t.Fatalf("errors = %d, want 1 (body %s)", len(document.Errors), rec.Body)
	}
	documentError := document.Errors[0]
	if documentError.Status != strconv.Itoa(status) {
		t.Errorf("error status = %q, want %d", documentError.Status, status)
	}
	if documentError.Code != code {
		t.Errorf("error code = %q, want %q", documentError.Code, code)
	}
	if documentError.Title != http.StatusText(status) {
		t.Errorf("error title = %q, want %q", documentError.Title, http.StatusText(status))
	}
	if documentError.Detail == "" {
		t.Error("error detail is empty")
	}
}

func TestIdempotentExecutesOnceAndReplays(t *testing.T) {
	const created = `{"data":{"type":"teams","id":"1"}}`
	service := newIdempotencyService(t, newReservationStore(), idempotency.Options{})
	var calls atomic.Int32
	r := newIdempotentRouter(t, service, func(c *gin.Context) {
		calls.Add(1)
		c.Header("Location", "/api/teams/1")
		c.Header("Content-Language", "en")
		c.Data(http.StatusCreated, MediaType, []byte(created))
	}, IdempotencyConfig{})

	first := idempotentRequest(r, "key-1", `{"data":{}}`)
	if first.Code != http.StatusCreated {
		t.Fatalf("first status = %d, want %d (body %s)", first.Code, http.StatusCreated, first.Body)
	}
	if first.Body.String() != created {
		t.Errorf("first body = %q, want %q", first.Body, created)
	}

	second := idempotentRequest(r, "key-1", `{"data":{}}`)
	if second.Code != http.StatusCreated {
		t.Fatalf("replay status = %d, want %d (body %s)", second.Code, http.StatusCreated, second.Body)
	}
	if second.Body.String() != created {
		t.Errorf("replay body = %q, want %q", second.Body, created)
	}
	if got := second.Header().Get("Content-Type"); got != MediaType {
		t.Errorf("replay Content-Type = %q, want %q", got, MediaType)
	}
	if got := second.Header().Get("Location"); got != "/api/teams/1" {
		t.Errorf("replay Location = %q, want the stored value", got)
	}
	if got := second.Header().Get("Content-Language"); got != "en" {
		t.Errorf("replay Content-Language = %q, want the stored value", got)
	}
	if calls.Load() != 1 {
		t.Errorf("handler calls = %d, want 1", calls.Load())
	}
}

func TestIdempotentReplaysOnlySafeHeaders(t *testing.T) {
	service := newIdempotencyService(t, newReservationStore(), idempotency.Options{})
	r := newIdempotentRouter(t, service, func(c *gin.Context) {
		c.Header("Set-Cookie", "session=secret")
		c.Header("Authorization", "Bearer secret")
		c.Header("Cache-Control", "private")
		c.Header("Link", `</api/teams?page[number]=2>; rel="next"`)
		c.Data(http.StatusOK, MediaType, []byte(`{"data":[]}`))
	}, IdempotencyConfig{})

	if first := idempotentRequest(r, "key", `{}`); first.Code != http.StatusOK {
		t.Fatalf("first status = %d, want %d", first.Code, http.StatusOK)
	}
	replay := idempotentRequest(r, "key", `{}`)

	for _, name := range []string{"Set-Cookie", "Authorization", "Cache-Control"} {
		if got := replay.Header().Get(name); got != "" {
			t.Errorf("replayed %s = %q, want it dropped", name, got)
		}
	}
	if got := replay.Header().Get("Link"); got == "" {
		t.Error("Link was not replayed")
	}
}

func TestIdempotentReturnsConflictWhileInProgress(t *testing.T) {
	service := newIdempotencyService(t, newReservationStore(), idempotency.Options{})
	started := make(chan struct{})
	unblock := make(chan struct{})
	var calls atomic.Int32
	r := newIdempotentRouter(t, service, func(c *gin.Context) {
		if calls.Add(1) == 1 {
			close(started)
			<-unblock
		}
		c.Data(http.StatusCreated, MediaType, []byte(`{"data":{}}`))
	}, IdempotencyConfig{})

	var first *httptest.ResponseRecorder
	done := make(chan struct{})
	go func() {
		defer close(done)
		first = idempotentRequest(r, "key", `{"data":{}}`)
	}()

	<-started
	second := idempotentRequest(r, "key", `{"data":{}}`)
	close(unblock)
	<-done

	assertIdempotencyError(t, second, http.StatusConflict, "idempotency_in_progress")
	if first.Code != http.StatusCreated {
		t.Fatalf("first status = %d, want %d (body %s)", first.Code, http.StatusCreated, first.Body)
	}
	if calls.Load() != 1 {
		t.Errorf("handler calls = %d, want 1", calls.Load())
	}
}

func TestIdempotentRejectsReusedKeyWithDifferentRequest(t *testing.T) {
	service := newIdempotencyService(t, newReservationStore(), idempotency.Options{})
	var calls atomic.Int32
	r := newIdempotentRouter(t, service, func(c *gin.Context) {
		calls.Add(1)
		c.Data(http.StatusCreated, MediaType, []byte(`{"data":{}}`))
	}, IdempotencyConfig{})

	if first := idempotentRequest(r, "key", `{"data":{"id":"one"}}`); first.Code != http.StatusCreated {
		t.Fatalf("first status = %d, want %d", first.Code, http.StatusCreated)
	}
	second := idempotentRequest(r, "key", `{"data":{"id":"two"}}`)

	assertIdempotencyError(t, second, http.StatusUnprocessableEntity, "idempotency_key_reused")
	if calls.Load() != 1 {
		t.Errorf("handler calls = %d, want 1", calls.Load())
	}
}

func TestIdempotentRequiresValidKey(t *testing.T) {
	tests := []struct {
		name string
		add  func(*http.Request)
		code string
	}{
		{
			name: "missing",
			add:  func(*http.Request) {},
			code: "idempotency_key_required",
		},
		{
			name: "empty",
			add:  func(r *http.Request) { r.Header.Set(IdempotencyKeyHeader, "") },
			code: "idempotency_key_required",
		},
		{
			name: "repeated",
			add: func(r *http.Request) {
				r.Header.Add(IdempotencyKeyHeader, "key")
				r.Header.Add(IdempotencyKeyHeader, "key")
			},
			code: "invalid_idempotency_key",
		},
		{
			name: "space",
			add:  func(r *http.Request) { r.Header.Set(IdempotencyKeyHeader, "a b") },
			code: "invalid_idempotency_key",
		},
		{
			name: "too long",
			add: func(r *http.Request) {
				r.Header.Set(IdempotencyKeyHeader, strings.Repeat("a", idempotency.MaxKeyLength+1))
			},
			code: "invalid_idempotency_key",
		},
		{
			name: "non ASCII",
			add:  func(r *http.Request) { r.Header.Set(IdempotencyKeyHeader, "clé") },
			code: "invalid_idempotency_key",
		},
		{
			name: "control character",
			add:  func(r *http.Request) { r.Header.Set(IdempotencyKeyHeader, "a\x01b") },
			code: "invalid_idempotency_key",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := newIdempotencyService(t, newReservationStore(), idempotency.Options{})
			var calls atomic.Int32
			r := newIdempotentRouter(t, service, func(c *gin.Context) {
				calls.Add(1)
				c.Status(http.StatusNoContent)
			}, IdempotencyConfig{})

			req := httptest.NewRequest(http.MethodPost, "/api/teams", strings.NewReader(`{}`))
			tt.add(req)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			assertIdempotencyError(t, rec, http.StatusBadRequest, tt.code)
			if calls.Load() != 0 {
				t.Errorf("handler calls = %d, want 0", calls.Load())
			}
		})
	}
}

func TestIdempotentFailsClosedWhenStoreIsUnavailable(t *testing.T) {
	tests := []struct {
		name   string
		claim  error
		status int
		code   string
	}{
		{
			name:   "unavailable",
			claim:  fmt.Errorf("%w: dial failed", cache.ErrUnavailable),
			status: http.StatusServiceUnavailable,
			code:   "idempotency_unavailable",
		},
		{
			name:   "other storage failure",
			claim:  errors.New("boom"),
			status: http.StatusInternalServerError,
			code:   "internal_error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newReservationStore()
			store.claimErr = tt.claim
			service := newIdempotencyService(t, store, idempotency.Options{})
			var calls atomic.Int32
			r := newIdempotentRouter(t, service, func(c *gin.Context) {
				calls.Add(1)
				c.Status(http.StatusNoContent)
			}, IdempotencyConfig{})

			rec := idempotentRequest(r, "key", `{}`)

			assertIdempotencyError(t, rec, tt.status, tt.code)
			if calls.Load() != 0 {
				t.Errorf("handler calls = %d, want 0", calls.Load())
			}
		})
	}
}

func TestIdempotentRejectsOversizedBody(t *testing.T) {
	service := newIdempotencyService(t, newReservationStore(), idempotency.Options{MaxRequestBodyBytes: 16})
	var calls atomic.Int32
	r := newIdempotentRouter(t, service, func(c *gin.Context) {
		calls.Add(1)
		c.Status(http.StatusNoContent)
	}, IdempotencyConfig{})

	rec := idempotentRequest(r, "key", strings.Repeat("a", 32))

	assertIdempotencyError(t, rec, http.StatusBadRequest, "invalid_document")
	if calls.Load() != 0 {
		t.Errorf("handler calls = %d, want 0", calls.Load())
	}
}

func TestIdempotentRestoresBodyForHandler(t *testing.T) {
	const body = `{"data":{"type":"teams"}}`
	service := newIdempotencyService(t, newReservationStore(), idempotency.Options{})
	r := newIdempotentRouter(t, service, func(c *gin.Context) {
		read, err := ReadBody(c)
		if err != nil {
			Error(c, http.StatusInternalServerError, "body unavailable.", "internal_error")
			return
		}
		if string(read) != body {
			Error(c, http.StatusInternalServerError, "body changed.", "internal_error")
			return
		}
		c.Status(http.StatusNoContent)
	}, IdempotencyConfig{})

	if rec := idempotentRequest(r, "key", body); rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusNoContent, rec.Body)
	}
}

func TestIdempotentPreservesRequestContext(t *testing.T) {
	type contextKey struct{}
	const key = "context-value"

	service := newIdempotencyService(t, newReservationStore(), idempotency.Options{})
	middleware, err := Idempotent(service, IdempotencyConfig{
		Scope: "teams.create",
		Actor: func(*gin.Context) (string, bool) { return "user-1", true },
	})
	if err != nil {
		t.Fatalf("build middleware: %v", err)
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/teams",
		func(c *gin.Context) {
			c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), contextKey{}, key))
			c.Next()
		},
		middleware,
		func(c *gin.Context) {
			if got := c.Request.Context().Value(contextKey{}); got != key {
				Error(c, http.StatusInternalServerError, "context lost.", "internal_error")
				return
			}
			c.Status(http.StatusNoContent)
		},
	)

	if rec := idempotentRequest(r, "key", `{}`); rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusNoContent, rec.Body)
	}
}
