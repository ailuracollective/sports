package valkey

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
)

func TestIntegrationIdempotencyLifecycle(t *testing.T) {
	root := newIntegrationStore(t)
	store, err := root.Idempotency("idempotency")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if ok, err := store.Claim(ctx, "request", "owner-1", "fingerprint-1", time.Minute); err != nil || !ok {
		t.Fatalf("claim: %v, %v", ok, err)
	}
	if ok, err := store.Claim(ctx, "request", "owner-2", "fingerprint-2", time.Minute); err != nil || ok {
		t.Fatalf("duplicate claim: %v, %v", ok, err)
	}
	record, err := store.Read(ctx, "request")
	if err != nil || record.State != cache.IdempotencyProcessing || record.Fingerprint != "fingerprint-1" {
		t.Fatalf("processing record: %+v, %v", record, err)
	}
	response := cache.IdempotencyRecord{Fingerprint: "caller-cannot-change", Status: 201, Headers: map[string]string{"Content-Type": "application/vnd.api+json"}, Body: []byte(`{"data":{"id":"1"}}`)}
	if ok, err := store.Complete(ctx, "request", "owner-2", response, time.Minute); err != nil || ok {
		t.Fatalf("stale completion: %v, %v", ok, err)
	}
	if ok, err := store.Complete(ctx, "request", "owner-1", response, time.Minute); err != nil || !ok {
		t.Fatalf("completion: %v, %v", ok, err)
	}
	record, err = store.Read(ctx, "request")
	if err != nil || record.State != cache.IdempotencyCompleted || record.Fingerprint != "fingerprint-1" || record.Status != 201 || string(record.Body) != string(response.Body) {
		t.Fatalf("completed record: %+v, %v", record, err)
	}
	if ok, err := store.Release(ctx, "request", "owner-1"); err != nil || ok {
		t.Fatalf("completed release: %v, %v", ok, err)
	}
	if ok, err := store.Complete(ctx, "request", "owner-1", response, time.Minute); err != nil || ok {
		t.Fatalf("repeat completion: %v, %v", ok, err)
	}
}

func TestIntegrationIdempotencyStaleOwnerAndExpiry(t *testing.T) {
	root := newIntegrationStore(t)
	store, err := root.Idempotency("idempotency")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if ok, err := store.Claim(ctx, "expiring", "old", "a", 100*time.Millisecond); err != nil || !ok {
		t.Fatalf("claim: %v, %v", ok, err)
	}
	time.Sleep(150 * time.Millisecond)
	if ok, err := store.Claim(ctx, "expiring", "new", "b", time.Minute); err != nil || !ok {
		t.Fatalf("reclaim: %v, %v", ok, err)
	}
	if ok, err := store.Release(ctx, "expiring", "old"); err != nil || ok {
		t.Fatalf("stale release: %v, %v", ok, err)
	}
	if ok, err := store.Complete(ctx, "expiring", "old", cache.IdempotencyRecord{Status: 200}, time.Minute); err != nil || ok {
		t.Fatalf("stale completion: %v, %v", ok, err)
	}
	if ok, err := store.Release(ctx, "expiring", "new"); err != nil || !ok {
		t.Fatalf("new release: %v, %v", ok, err)
	}
	if _, err := store.Read(ctx, "expiring"); !errors.Is(err, cache.ErrMiss) {
		t.Fatalf("read released: %v", err)
	}
}

func TestIntegrationIdempotencyConcurrentClaim(t *testing.T) {
	root := newIntegrationStore(t)
	store, err := root.Idempotency("idempotency")
	if err != nil {
		t.Fatal(err)
	}
	const n = 20
	var wins atomic.Int32
	var wg sync.WaitGroup
	errorsCh := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			ok, err := store.Claim(context.Background(), "same-key", fmt.Sprintf("owner-%d", i), "fingerprint", time.Minute)
			if err != nil {
				errorsCh <- err
				return
			}
			if ok {
				wins.Add(1)
			}
		}(i)
	}
	wg.Wait()
	close(errorsCh)
	for err := range errorsCh {
		t.Error(err)
	}
	if wins.Load() != 1 {
		t.Fatalf("claim winners = %d, want 1", wins.Load())
	}
}

func TestIdempotencyFailClosedAndValidation(t *testing.T) {
	opts := testOptions()
	opts.FailOpen = true
	root, err := Open(opts)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	store, err := root.Idempotency("idempotency")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Claim(context.Background(), "key", "owner", "fingerprint", time.Minute); !errors.Is(err, cache.ErrUnavailable) {
		t.Fatalf("claim outage = %v", err)
	}
	if _, err := store.Read(context.Background(), "key"); !errors.Is(err, cache.ErrUnavailable) {
		t.Fatalf("read outage = %v", err)
	}
	if _, err := store.Release(context.Background(), "key", "owner"); !errors.Is(err, cache.ErrUnavailable) {
		t.Fatalf("release outage = %v", err)
	}
	if _, err := store.Complete(context.Background(), "key", "owner", cache.IdempotencyRecord{Status: 200}, time.Minute); !errors.Is(err, cache.ErrUnavailable) {
		t.Fatalf("complete outage = %v", err)
	}
	if _, err := store.Claim(context.Background(), "key", "owner", "fingerprint", cache.NoExpiration); !errors.Is(err, cache.ErrInvalidTTL) {
		t.Fatalf("invalid ttl = %v", err)
	}
	if _, err := store.Claim(context.Background(), "key", "", "fingerprint", time.Minute); !errors.Is(err, cache.ErrInvalidReservation) {
		t.Fatalf("invalid owner = %v", err)
	}
	if _, err := store.Claim(context.Background(), "key", "owner", "", time.Minute); !errors.Is(err, cache.ErrInvalidReservation) {
		t.Fatalf("invalid fingerprint = %v", err)
	}
}

func TestIntegrationIdempotencyNamespaceIsolation(t *testing.T) {
	root := newIntegrationStore(t)
	first, err := root.Idempotency("first")
	if err != nil {
		t.Fatal(err)
	}
	second, err := root.Idempotency("second")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if ok, err := first.Claim(ctx, "same", "one", "a", time.Minute); err != nil || !ok {
		t.Fatalf("first claim: %v, %v", ok, err)
	}
	if ok, err := second.Claim(ctx, "same", "two", "b", time.Minute); err != nil || !ok {
		t.Fatalf("second claim: %v, %v", ok, err)
	}
	if record, err := second.Read(ctx, "same"); err != nil || record.Fingerprint != "b" {
		t.Fatalf("second read: %+v, %v", record, err)
	}
}
