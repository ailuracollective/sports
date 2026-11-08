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

func TestIdempotentWriterEdgeCases(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		handle func(*gin.Context)
	}{
		{
			name:   "implicit status",
			status: http.StatusOK,
			body:   "ok",
			handle: func(c *gin.Context) {
				_, _ = c.Writer.Write([]byte("ok"))
			},
		},
		{
			name:   "no content",
			status: http.StatusNoContent,
			body:   "",
			handle: func(c *gin.Context) {
				c.Status(http.StatusNoContent)
			},
		},
		{
			name:   "write string",
			status: http.StatusOK,
			body:   "hello",
			handle: func(c *gin.Context) {
				_, _ = c.Writer.WriteString("hello")
			},
		},
		{
			name:   "repeated write header",
			status: http.StatusCreated,
			body:   "created",
			handle: func(c *gin.Context) {
				c.Writer.WriteHeader(http.StatusCreated)
				_, _ = c.Writer.Write([]byte("created"))
				c.Writer.WriteHeader(http.StatusAccepted)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := newIdempotencyService(t, newReservationStore(), idempotency.Options{})
			var calls atomic.Int32
			r := newIdempotentRouter(t, service, func(c *gin.Context) {
				calls.Add(1)
				tt.handle(c)
			}, IdempotencyConfig{})

			first := idempotentRequest(r, "key", `{}`)
			if first.Code != tt.status || first.Body.String() != tt.body {
				t.Fatalf("first = %d %q, want %d %q", first.Code, first.Body, tt.status, tt.body)
			}

			second := idempotentRequest(r, "key", `{}`)
			if second.Code != tt.status || second.Body.String() != tt.body {
				t.Fatalf("second = %d %q, want %d %q", second.Code, second.Body, tt.status, tt.body)
			}
			if calls.Load() != 1 {
				t.Errorf("handler calls = %d, want 1", calls.Load())
			}
		})
	}
}

func TestIdempotentDoesNotRetainUnsuccessfulResponses(t *testing.T) {
	store := newReservationStore()
	service := newIdempotencyService(t, store, idempotency.Options{})
	var calls atomic.Int32
	r := newIdempotentRouter(t, service, func(c *gin.Context) {
		calls.Add(1)
		Error(c, http.StatusNotFound, "Resource not found.", "not_found")
	}, IdempotencyConfig{})

	first := idempotentRequest(r, "key", `{}`)
	assertIdempotencyError(t, first, http.StatusNotFound, "not_found")
	if store.stored() != 0 {
		t.Fatalf("stored records = %d, want 0", store.stored())
	}

	second := idempotentRequest(r, "key", `{}`)
	assertIdempotencyError(t, second, http.StatusNotFound, "not_found")
	if calls.Load() != 2 {
		t.Errorf("handler calls = %d, want 2 (errors are not retained)", calls.Load())
	}
}

func TestIdempotentDoesNotRetainOversizedResponses(t *testing.T) {
	store := newReservationStore()
	service := newIdempotencyService(t, store, idempotency.Options{MaxResponseBodyBytes: 8})
	const payload = "0123456789abcdef0123456789abcdef"
	var calls atomic.Int32
	r := newIdempotentRouter(t, service, func(c *gin.Context) {
		calls.Add(1)
		c.Data(http.StatusOK, "text/plain", []byte(payload))
	}, IdempotencyConfig{})

	first := idempotentRequest(r, "key", `{}`)
	if first.Code != http.StatusOK || first.Body.String() != payload {
		t.Fatalf("first = %d %q, want %d %q", first.Code, first.Body, http.StatusOK, payload)
	}
	if store.stored() != 0 {
		t.Fatalf("stored records = %d, want 0", store.stored())
	}

	second := idempotentRequest(r, "key", `{}`)
	if second.Code != http.StatusOK || second.Body.String() != payload {
		t.Fatalf("second = %d %q, want %d %q", second.Code, second.Body, http.StatusOK, payload)
	}
	if calls.Load() != 2 {
		t.Errorf("handler calls = %d, want 2 (oversized response is not retained)", calls.Load())
	}
}

func TestIdempotentConstructorValidation(t *testing.T) {
	service := newIdempotencyService(t, newReservationStore(), idempotency.Options{})

	if _, err := Idempotent(nil, IdempotencyConfig{Scope: "teams.create"}); err == nil {
		t.Error("nil service accepted")
	}
	if _, err := Idempotent(service, IdempotencyConfig{}); err == nil {
		t.Error("empty scope accepted")
	}
	if _, err := Idempotent(service, IdempotencyConfig{Scope: "Teams"}); err == nil {
		t.Error("invalid scope accepted")
	}
	if _, err := Idempotent(service, IdempotencyConfig{Scope: "teams.create"}); err != nil {
		t.Errorf("valid configuration rejected: %v", err)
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
