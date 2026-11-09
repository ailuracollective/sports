package valkey

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
)

// These tests need a real Valkey server. They are skipped unless
// CACHE_TEST_ADDR points at one, so the default `go test ./...` stays
// self-contained:
//
//	CACHE_TEST_ADDR=127.0.0.1:6379 \
//	CACHE_TEST_PASSWORD=sports-dev \
//	CACHE_TEST_DB=15 \
//	go test ./internal/platform/cache/valkey -count=1

func TestIntegrationLifecycleAndTypes(t *testing.T) {
	store := newIntegrationStore(t)
	ctx := context.Background()

	type record struct {
		Name string   `json:"name"`
		Age  int      `json:"age"`
		Tags []string `json:"tags"`
	}

	when := time.Now().UTC().Truncate(time.Millisecond)
	values := map[string]any{
		"string": "hello",
		"int":    42,
		"bool":   true,
		"struct": record{Name: "Ada", Age: 36, Tags: []string{"math", "code"}},
		"map":    map[string]int{"a": 1, "b": 2},
		"bytes":  []byte{0x00, 0x01, 0xfe, 0xff},
		"time":   when,
	}
	for key, value := range values {
		if err := store.Set(ctx, key, value, time.Minute); err != nil {
			t.Fatalf("Set(%s) error = %v", key, err)
		}
	}

	if got, err := cache.Get[string](ctx, store, "string"); err != nil || got != "hello" {
		t.Errorf("Get(string) = %q, %v; want hello, nil", got, err)
	}
	if got, err := cache.Get[int](ctx, store, "int"); err != nil || got != 42 {
		t.Errorf("Get(int) = %d, %v; want 42, nil", got, err)
	}
	if got, err := cache.Get[bool](ctx, store, "bool"); err != nil || !got {
		t.Errorf("Get(bool) = %v, %v; want true, nil", got, err)
	}
	if got, err := cache.Get[record](ctx, store, "struct"); err != nil || got.Name != "Ada" || len(got.Tags) != 2 {
		t.Errorf("Get(struct) = %+v, %v; want the stored record", got, err)
	}
	if got, err := cache.Get[map[string]int](ctx, store, "map"); err != nil || got["b"] != 2 {
		t.Errorf("Get(map) = %+v, %v; want the stored map", got, err)
	}
	if got, err := cache.Get[[]byte](ctx, store, "bytes"); err != nil || len(got) != 4 || got[3] != 0xff {
		t.Errorf("Get(bytes) = %v, %v; want the stored bytes", got, err)
	}
	if got, err := cache.Get[time.Time](ctx, store, "time"); err != nil || !got.Equal(when) {
		t.Errorf("Get(time) = %s, %v; want %s", got, err, when)
	}

	if ok, err := store.Exists(ctx, "string"); err != nil || !ok {
		t.Errorf("Exists(string) = %v, %v; want true, nil", ok, err)
	}
	if ok, err := store.Exists(ctx, "missing"); err != nil || ok {
		t.Errorf("Exists(missing) = %v, %v; want false, nil", ok, err)
	}
	if deleted, err := store.Delete(ctx, "string"); err != nil || !deleted {
		t.Errorf("Delete(string) = %v, %v; want true, nil", deleted, err)
	}
	if deleted, err := store.Delete(ctx, "string"); err != nil || deleted {
		t.Errorf("Delete(string) twice = %v, %v; want false, nil", deleted, err)
	}
	if _, err := cache.Get[string](ctx, store, "string"); !errors.Is(err, cache.ErrMiss) {
		t.Errorf("Get(deleted) error = %v, want ErrMiss", err)
	}
}

func TestIntegrationTTL(t *testing.T) {
	store := newIntegrationStore(t)
	ctx := context.Background()

	if err := store.Set(ctx, "default", "value", cache.DefaultTTL); err != nil {
		t.Fatalf("Set(default TTL) error = %v", err)
	}
	ttl, err := store.TTL(ctx, "default")
	if err != nil {
		t.Fatalf("TTL(default) error = %v", err)
	}
	if ttl <= 50*time.Second || ttl > time.Minute {
		t.Errorf("TTL(default) = %s, want the one-minute default", ttl)
	}

	if err := store.Set(ctx, "persistent", "value", cache.NoExpiration); err != nil {
		t.Fatalf("Set(persistent) error = %v", err)
	}
	if ttl, err := store.TTL(ctx, "persistent"); err != nil || ttl != cache.NoExpiration {
		t.Errorf("TTL(persistent) = %s, %v; want NoExpiration, nil", ttl, err)
	}

	if err := store.Set(ctx, "short", "value", 200*time.Millisecond); err != nil {
		t.Fatalf("Set(short TTL) error = %v", err)
	}
	ttl, err = store.TTL(ctx, "short")
	if err != nil {
		t.Fatalf("TTL(short) error = %v", err)
	}
	if ttl <= 0 || ttl > 200*time.Millisecond {
		t.Errorf("TTL(short) = %s, want a positive value below 200ms", ttl)
	}
	time.Sleep(300 * time.Millisecond)
	if _, err := cache.Get[string](ctx, store, "short"); !errors.Is(err, cache.ErrMiss) {
		t.Errorf("Get(expired) error = %v, want ErrMiss", err)
	}
	if _, err := store.TTL(ctx, "short"); !errors.Is(err, cache.ErrMiss) {
		t.Errorf("TTL(expired) error = %v, want ErrMiss", err)
	}

	if err := store.Set(ctx, "extended", "value", time.Second); err != nil {
		t.Fatalf("Set(extended) error = %v", err)
	}
	if ok, err := store.Expire(ctx, "extended", cache.NoExpiration); err != nil || !ok {
		t.Fatalf("Expire(persistent) = %v, %v; want true, nil", ok, err)
	}
	if ttl, err := store.TTL(ctx, "extended"); err != nil || ttl != cache.NoExpiration {
		t.Errorf("TTL(extended) = %s, %v; want NoExpiration, nil", ttl, err)
	}
	if ok, err := store.Expire(ctx, "extended", 2*time.Second); err != nil || !ok {
		t.Fatalf("Expire(2s) = %v, %v; want true, nil", ok, err)
	}
	if ttl, err := store.TTL(ctx, "extended"); err != nil || ttl <= 0 || ttl > 2*time.Second {
		t.Errorf("TTL(extended) = %s, %v; want a positive value below 2s", ttl, err)
	}
	if ok, err := store.Expire(ctx, "missing", time.Second); err != nil || ok {
		t.Errorf("Expire(missing) = %v, %v; want false, nil", ok, err)
	}
}

func TestIntegrationHit(t *testing.T) {
	store := newIntegrationStore(t)
	ctx := context.Background()

	if _, err := store.Delete(ctx, "counter"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	count, remaining, err := store.Hit(ctx, "counter", time.Minute)
	if err != nil || count != 1 {
		t.Fatalf("Hit() = %d, %v; want 1 with a full window", count, err)
	}
	if remaining <= 0 || remaining > time.Minute {
		t.Errorf("remaining = %s, want within the window", remaining)
	}

	before, err := store.TTL(ctx, "counter")
	if err != nil {
		t.Fatalf("TTL() error = %v", err)
	}
	if count, _, err := store.Hit(ctx, "counter", time.Minute); err != nil || count != 2 {
		t.Fatalf("second Hit() = %d, %v; want 2", count, err)
	}
	after, err := store.TTL(ctx, "counter")
	if err != nil {
		t.Fatalf("TTL() after Hit error = %v", err)
	}
	if after > before {
		t.Errorf("TTL extended: %s > %s; a hit must not renew the window", after, before)
	}

	if _, err := store.Delete(ctx, "counter"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if count, remaining, err := store.Hit(ctx, "counter", time.Minute); err != nil || count != 1 || remaining < before {
		t.Errorf("recreated Hit() = %d, %s; want a new full window", count, remaining)
	}
}
func newIntegrationStore(t *testing.T) *Store {
	t.Helper()
	options := integrationOptions(t)
	store, err := Open(options)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := store.Clear(ctx); err != nil {
			t.Logf("cleanup Clear() error = %v", err)
		}
		if err := store.Close(); err != nil {
			t.Logf("cleanup Close() error = %v", err)
		}
	})
	return store
}

func integrationOptions(t *testing.T) Options {
	t.Helper()
	address := os.Getenv("CACHE_TEST_ADDR")
	if address == "" {
		t.Skip("CACHE_TEST_ADDR is not set; set it to a real Valkey address to run integration tests")
	}
	host, portText, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatalf("CACHE_TEST_ADDR %q is not host:port: %v", address, err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatalf("CACHE_TEST_ADDR %q has an invalid port: %v", address, err)
	}
	db := 0
	if raw := os.Getenv("CACHE_TEST_DB"); raw != "" {
		db, err = strconv.Atoi(raw)
		if err != nil {
			t.Fatalf("CACHE_TEST_DB %q is not an integer: %v", raw, err)
		}
	}

	return Options{
		Host:        host,
		Port:        port,
		Password:    os.Getenv("CACHE_TEST_PASSWORD"),
		DB:          db,
		Namespace:   integrationNamespace(),
		DefaultTTL:  time.Minute,
		Timeout:     2 * time.Second,
		DialTimeout: 2 * time.Second,
	}
}

var integrationNamespaceSeq atomic.Uint64

func integrationNamespace() string {
	return fmt.Sprintf("test-%d-%d", os.Getpid(), integrationNamespaceSeq.Add(1))
}

func newIntegrationAdmin(t *testing.T) *redis.Client {
	t.Helper()
	options := integrationOptions(t)
	client := redis.NewClient(&redis.Options{
		Addr:     net.JoinHostPort(options.Host, strconv.Itoa(options.Port)),
		Password: options.Password,
		DB:       options.DB,
	})
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Logf("admin Close() error = %v", err)
		}
	})
	return client
}
