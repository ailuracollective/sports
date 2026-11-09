package function

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/cache/valkey"
	"github.com/ailuracollective/sports/api/internal/platform/config"
)

// TestIntegrationIdempotentConcurrentConflict proves a second identical
// request is rejected while the first one still runs, and that the completed
// response replays afterwards.
func TestIntegrationIdempotentConcurrentConflict(t *testing.T) {
	store := newIntegrationValkey(t, integrationNamespace())
	reservations, err := store.Idempotency("idempotency")
	if err != nil {
		t.Fatalf("Idempotency() error = %v", err)
	}
	service, err := newIdempotencyService(config.Config{}, reservations, mustStateMachines(t))
	if err != nil {
		t.Fatalf("newIdempotencyService() error = %v", err)
	}

	var calls atomic.Int32
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	router := idempotentTestRouter(t, service, "test.concurrent", func(c *gin.Context) {
		calls.Add(1)
		started <- struct{}{}
		<-release
		c.JSON(http.StatusOK, gin.H{"data": "done"})
	})

	first := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		router.ServeHTTP(first, idempotentRequest(http.MethodPost, "/protected", `{"value":1}`, "concurrent-key"))
		close(done)
	}()

	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("the first request never reached the handler")
	}

	second := httptest.NewRecorder()
	router.ServeHTTP(second, idempotentRequest(http.MethodPost, "/protected", `{"value":1}`, "concurrent-key"))
	if second.Code != http.StatusConflict {
		t.Fatalf("concurrent status = %d, want %d (body %s)", second.Code, http.StatusConflict, second.Body)
	}
	if got := errorCode(t, second); got != "idempotency_in_progress" {
		t.Errorf("concurrent code = %q, want idempotency_in_progress", got)
	}

	close(release)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the first request did not finish")
	}
	if first.Code != http.StatusOK {
		t.Fatalf("first status = %d, want %d (body %s)", first.Code, http.StatusOK, first.Body)
	}

	replay := httptest.NewRecorder()
	router.ServeHTTP(replay, idempotentRequest(http.MethodPost, "/protected", `{"value":1}`, "concurrent-key"))
	if replay.Code != http.StatusOK {
		t.Fatalf("replay status = %d, want %d (body %s)", replay.Code, http.StatusOK, replay.Body)
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("handler calls = %d, want 1", got)
	}
}

// TestIntegrationIdempotentRetainsAfterClientDisconnect proves a client that
// hangs up mid-handler still gets replay: the reservation outlives the canceled
// request context, so the retry does not execute the handler again.
func TestIntegrationIdempotentRetainsAfterClientDisconnect(t *testing.T) {
	store := newIntegrationValkey(t, integrationNamespace())
	reservations, err := store.Idempotency("idempotency")
	if err != nil {
		t.Fatalf("Idempotency() error = %v", err)
	}
	service, err := newIdempotencyService(config.Config{}, reservations, mustStateMachines(t))
	if err != nil {
		t.Fatalf("newIdempotencyService() error = %v", err)
	}

	var calls atomic.Int32
	cancel := context.CancelFunc(func() {})
	router := idempotentTestRouter(t, service, "test.disconnect", func(c *gin.Context) {
		calls.Add(1)
		// The client hangs up mid-request: the context dies after the
		// handler ran, before the store retains the response.
		cancel()
		c.JSON(http.StatusOK, gin.H{"data": "done"})
	})

	req := idempotentRequest(http.MethodPost, "/protected", `{"value":1}`, "disconnect-key")
	reqCtx, stop := context.WithCancel(req.Context())
	cancel = stop
	defer stop()

	first := httptest.NewRecorder()
	router.ServeHTTP(first, req.WithContext(reqCtx))
	if first.Code != http.StatusOK {
		t.Fatalf("first status = %d, want %d (body %s)", first.Code, http.StatusOK, first.Body)
	}

	replay := httptest.NewRecorder()
	router.ServeHTTP(replay, idempotentRequest(http.MethodPost, "/protected", `{"value":1}`, "disconnect-key"))
	if replay.Code != http.StatusOK {
		t.Fatalf("replay status = %d, want %d (body %s)", replay.Code, http.StatusOK, replay.Body)
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("handler calls = %d, want 1: the reservation did not survive the canceled context", got)
	}
}

// TestIntegrationIdempotentExpiry proves a completed response stops replaying
// once its retention TTL elapses.
func TestIntegrationIdempotentExpiry(t *testing.T) {
	store := newIntegrationValkey(t, integrationNamespace())
	reservations, err := store.Idempotency("idempotency")
	if err != nil {
		t.Fatalf("Idempotency() error = %v", err)
	}
	service, err := newIdempotencyService(config.Config{IdempotencyRetentionTTL: 50 * time.Millisecond}, reservations, mustStateMachines(t))
	if err != nil {
		t.Fatalf("newIdempotencyService() error = %v", err)
	}

	var calls atomic.Int32
	router := idempotentTestRouter(t, service, "test.expiry", func(c *gin.Context) {
		calls.Add(1)
		c.JSON(http.StatusOK, gin.H{"call": calls.Load()})
	})

	if rec := httptest.NewRecorder(); true {
		router.ServeHTTP(rec, idempotentRequest(http.MethodPost, "/protected", `{"value":1}`, "expiry-key"))
		if rec.Code != http.StatusOK {
			t.Fatalf("first status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body)
		}
	}
	router.ServeHTTP(httptest.NewRecorder(), idempotentRequest(http.MethodPost, "/protected", `{"value":1}`, "expiry-key"))
	if got := calls.Load(); got != 1 {
		t.Fatalf("handler calls before expiry = %d, want 1", got)
	}

	time.Sleep(200 * time.Millisecond)

	after := httptest.NewRecorder()
	router.ServeHTTP(after, idempotentRequest(http.MethodPost, "/protected", `{"value":1}`, "expiry-key"))
	if after.Code != http.StatusOK {
		t.Fatalf("post-expiry status = %d, want %d (body %s)", after.Code, http.StatusOK, after.Body)
	}
	if got := calls.Load(); got != 2 {
		t.Errorf("handler calls after expiry = %d, want 2", got)
	}
}

// TestIntegrationIdempotentOutage proves an unreachable reservation store
// fails closed with 503 instead of running the protected operation.
func TestIntegrationIdempotentOutage(t *testing.T) {
	store, err := valkey.Open(valkey.Options{
		Host:        "127.0.0.1",
		Port:        closedPort(t),
		Namespace:   integrationNamespace(),
		DefaultTTL:  time.Minute,
		Timeout:     200 * time.Millisecond,
		DialTimeout: 200 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	reservations, err := store.Idempotency("idempotency")
	if err != nil {
		t.Fatalf("Idempotency() error = %v", err)
	}
	service, err := newIdempotencyService(config.Config{}, reservations, mustStateMachines(t))
	if err != nil {
		t.Fatalf("newIdempotencyService() error = %v", err)
	}

	var ran atomic.Bool
	router := idempotentTestRouter(t, service, "test.outage", func(c *gin.Context) {
		ran.Store(true)
		c.Status(http.StatusNoContent)
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, idempotentRequest(http.MethodPost, "/protected", `{"value":1}`, "outage-key"))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusServiceUnavailable, rec.Body)
	}
	if got := errorCode(t, rec); got != "idempotency_unavailable" {
		t.Errorf("error code = %q, want idempotency_unavailable", got)
	}
	if ran.Load() {
		t.Error("the protected handler ran during an outage")
	}
}
