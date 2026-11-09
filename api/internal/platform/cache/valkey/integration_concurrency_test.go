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

func TestIntegrationNamespacesAndClear(t *testing.T) {
	root := newIntegrationStore(t)
	ctx := context.Background()

	auth, err := root.WithNamespace("auth")
	if err != nil {
		t.Fatalf("WithNamespace(auth) error = %v", err)
	}
	catalog, err := root.WithNamespace("catalog")
	if err != nil {
		t.Fatalf("WithNamespace(catalog) error = %v", err)
	}
	sessions, err := auth.WithNamespace("sessions")
	if err != nil {
		t.Fatalf("nested WithNamespace() error = %v", err)
	}

	for store, key := range map[cache.Store]string{
		root:     "root-key",
		auth:     "auth-key",
		catalog:  "catalog-key",
		sessions: "session-key",
	} {
		if err := store.Set(ctx, key, "value", time.Minute); err != nil {
			t.Fatalf("Set(%s) error = %v", key, err)
		}
	}

	if _, err := cache.Get[string](ctx, auth, "root-key"); !errors.Is(err, cache.ErrMiss) {
		t.Errorf("auth read root key error = %v, want ErrMiss", err)
	}
	if _, err := cache.Get[string](ctx, root, "auth-key"); !errors.Is(err, cache.ErrMiss) {
		t.Errorf("root read auth key error = %v, want ErrMiss", err)
	}

	deleted, err := auth.Clear(ctx)
	if err != nil {
		t.Fatalf("auth.Clear() error = %v", err)
	}
	if deleted != 2 {
		t.Errorf("auth.Clear() = %d, want 2 (auth key and its sessions child)", deleted)
	}
	if _, err := cache.Get[string](ctx, sessions, "session-key"); !errors.Is(err, cache.ErrMiss) {
		t.Errorf("session key survived auth.Clear(): %v", err)
	}
	if ok, err := catalog.Exists(ctx, "catalog-key"); err != nil || !ok {
		t.Errorf("catalog key after auth.Clear() = %v, %v; want true, nil", ok, err)
	}
	if ok, err := root.Exists(ctx, "root-key"); err != nil || !ok {
		t.Errorf("root key after auth.Clear() = %v, %v; want true, nil", ok, err)
	}

	deleted, err = root.Clear(ctx)
	if err != nil {
		t.Fatalf("root.Clear() error = %v", err)
	}
	if deleted != 2 {
		t.Errorf("root.Clear() = %d, want the two remaining keys", deleted)
	}
	if _, err := cache.Get[string](ctx, catalog, "catalog-key"); !errors.Is(err, cache.ErrMiss) {
		t.Errorf("catalog key survived root.Clear(): %v", err)
	}
}

func TestIntegrationRemember(t *testing.T) {
	store := newIntegrationStore(t)
	ctx := context.Background()

	loads := 0
	load := func(context.Context) (string, error) {
		loads++
		return "generated", nil
	}
	first, err := cache.Remember(ctx, store, "remembered", time.Minute, load)
	if err != nil {
		t.Fatalf("Remember() error = %v", err)
	}
	if first != "generated" {
		t.Errorf("Remember() = %q, want %q", first, "generated")
	}
	if loads != 1 {
		t.Errorf("loader calls = %d, want 1", loads)
	}

	second, err := cache.Remember(ctx, store, "remembered", time.Minute, load)
	if err != nil {
		t.Fatalf("Remember() hit error = %v", err)
	}
	if second != "generated" {
		t.Errorf("Remember() hit = %q, want %q", second, "generated")
	}
	if loads != 1 {
		t.Errorf("loader calls after hit = %d, want 1", loads)
	}

	wantErr := errors.New("generation failed")
	if _, err := cache.Remember(ctx, store, "failed", time.Minute, func(context.Context) (string, error) {
		return "", wantErr
	}); !errors.Is(err, wantErr) {
		t.Fatalf("Remember(loader error) error = %v, want %v", err, wantErr)
	}
	if ok, err := store.Exists(ctx, "failed"); err != nil || ok {
		t.Errorf("failed load was cached: %v, %v", ok, err)
	}
}

func TestIntegrationRememberConcurrent(t *testing.T) {
	store := newIntegrationStore(t)
	ctx := context.Background()

	var loads atomic.Int32
	load := func(context.Context) (int, error) {
		loads.Add(1)
		time.Sleep(50 * time.Millisecond)
		return 7, nil
	}

	const callers = 16
	var wg sync.WaitGroup
	errs := make(chan error, callers)
	results := make(chan int, callers)
	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			value, err := cache.Remember(ctx, store, "concurrent", time.Minute, load)
			if err != nil {
				errs <- err
				return
			}
			results <- value
		}()
	}
	wg.Wait()
	close(errs)
	close(results)

	for err := range errs {
		t.Errorf("Remember() error = %v", err)
	}
	for value := range results {
		if value != 7 {
			t.Errorf("Remember() = %d, want 7", value)
		}
	}
	if got := loads.Load(); got != 1 {
		t.Errorf("loader calls = %d, want 1 (singleflight)", got)
	}
}

func TestIntegrationConcurrentOperations(t *testing.T) {
	store := newIntegrationStore(t)
	ctx := context.Background()

	const workers = 12
	const perWorker = 8
	var wg sync.WaitGroup
	errs := make(chan error, workers*perWorker)
	for worker := range workers {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for i := range perWorker {
				key := fmt.Sprintf("key-%d-%d", worker, i)
				value := fmt.Sprintf("value-%d-%d", worker, i)
				if err := store.Set(ctx, key, value, time.Minute); err != nil {
					errs <- err
					continue
				}
				got, err := cache.Get[string](ctx, store, key)
				if err != nil {
					errs <- err
					continue
				}
				if got != value {
					errs <- fmt.Errorf("%s = %q, want %q", key, got, value)
				}
			}
		}(worker)
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("concurrent operation: %v", err)
	}
}

func TestIntegrationReconnectAfterConnectionLoss(t *testing.T) {
	store := newIntegrationStore(t)
	ctx := context.Background()

	if err := store.Set(ctx, "before-kill", "value", time.Minute); err != nil {
		t.Fatalf("Set(before kill) error = %v", err)
	}

	admin := newIntegrationAdmin(t)
	if _, err := admin.Do(ctx, "CLIENT", "KILL", "TYPE", "normal", "SKIPME", "yes").Result(); err != nil {
		t.Fatalf("CLIENT KILL error = %v", err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for {
		err := store.Ping(ctx)
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("store did not reconnect: %v", err)
		}
		time.Sleep(50 * time.Millisecond)
	}

	if err := store.Set(ctx, "after-kill", "value", time.Minute); err != nil {
		t.Fatalf("Set(after kill) error = %v", err)
	}
	if got, err := cache.Get[string](ctx, store, "after-kill"); err != nil || got != "value" {
		t.Errorf("Get(after kill) = %q, %v; want value, nil", got, err)
	}
}

func TestIntegrationDecodeMismatchIsNotAnOutage(t *testing.T) {
	store := newIntegrationStore(t)
	ctx := context.Background()

	if err := store.Set(ctx, "text", "hello", time.Minute); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	var number int
	err := store.Get(ctx, "text", &number)
	if err == nil {
		t.Fatal("Get(text into int) error = nil, want a decode error")
	}
	if errors.Is(err, cache.ErrUnavailable) || errors.Is(err, cache.ErrMiss) {
		t.Errorf("decode error = %v, want it classified as a data error", err)
	}
}
