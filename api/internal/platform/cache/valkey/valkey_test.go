package valkey

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
)

func testOptions() Options {
	return Options{
		Host:        "127.0.0.1",
		Port:        1, // closed port: operations fail without reaching a server
		Namespace:   "sports-test",
		DefaultTTL:  time.Minute,
		Timeout:     100 * time.Millisecond,
		DialTimeout: 100 * time.Millisecond,
	}
}

func TestOpenValidatesOptions(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Options)
	}{
		{name: "empty host", change: func(o *Options) { o.Host = " " }},
		{name: "port zero", change: func(o *Options) { o.Port = 0 }},
		{name: "port too high", change: func(o *Options) { o.Port = 70000 }},
		{name: "negative DB", change: func(o *Options) { o.DB = -1 }},
		{name: "empty namespace", change: func(o *Options) { o.Namespace = "" }},
		{name: "invalid namespace", change: func(o *Options) { o.Namespace = "Sports Auth" }},
		{name: "zero default TTL", change: func(o *Options) { o.DefaultTTL = 0 }},
		{name: "sub-millisecond default TTL", change: func(o *Options) { o.DefaultTTL = time.Microsecond }},
		{name: "zero timeout", change: func(o *Options) { o.Timeout = 0 }},
		{name: "zero dial timeout", change: func(o *Options) { o.DialTimeout = 0 }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			options := testOptions()
			tt.change(&options)
			store, err := Open(options)
			if err == nil {
				_ = store.Close()
				t.Fatal("Open() error = nil, want an error")
			}
		})
	}
}

func TestStoreHit(t *testing.T) {
	ctx := context.Background()

	t.Run("requires a positive ttl", func(t *testing.T) {
		store, err := Open(testOptions())
		if err != nil {
			t.Fatalf("Open() error = %v", err)
		}
		defer store.Close()
		if _, _, err := store.Hit(ctx, "counter", cache.NoExpiration); !errors.Is(err, cache.ErrInvalidTTL) {
			t.Errorf("Hit(NoExpiration) error = %v, want ErrInvalidTTL", err)
		}
	})

	t.Run("rejects use after Close", func(t *testing.T) {
		store, err := Open(testOptions())
		if err != nil {
			t.Fatalf("Open() error = %v", err)
		}
		if err := store.Close(); err != nil {
			t.Fatalf("Close() error = %v", err)
		}
		if _, _, err := store.Hit(ctx, "counter", time.Minute); !errors.Is(err, cache.ErrClosed) {
			t.Errorf("Hit() error = %v, want ErrClosed", err)
		}
	})

	t.Run("degrades an outage when fail-open", func(t *testing.T) {
		options := testOptions()
		options.FailOpen = true
		store, err := Open(options)
		if err != nil {
			t.Fatalf("Open() error = %v", err)
		}
		defer store.Close()
		count, remaining, err := store.Hit(ctx, "counter", time.Minute)
		if err != nil || count != 0 || remaining != 0 {
			t.Errorf("Hit() = %d, %s, %v; want 0, 0, nil (degraded)", count, remaining, err)
		}
	})

	t.Run("reports an outage without fail-open", func(t *testing.T) {
		store, err := Open(testOptions())
		if err != nil {
			t.Fatalf("Open() error = %v", err)
		}
		defer store.Close()
		if _, _, err := store.Hit(ctx, "counter", time.Minute); !errors.Is(err, cache.ErrUnavailable) {
			t.Errorf("Hit() error = %v, want ErrUnavailable", err)
		}
	})
}

func TestStoreLifecycle(t *testing.T) {
	store, err := Open(testOptions())
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("first Close() error = %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("second Close() error = %v", err)
	}

	ctx := context.Background()
	var out string
	if err := store.Get(ctx, "key", &out); !errors.Is(err, cache.ErrClosed) {
		t.Errorf("Get() after Close error = %v, want ErrClosed", err)
	}
	if err := store.Set(ctx, "key", "value", time.Minute); !errors.Is(err, cache.ErrClosed) {
		t.Errorf("Set() after Close error = %v, want ErrClosed", err)
	}
	if _, err := store.Delete(ctx, "key"); !errors.Is(err, cache.ErrClosed) {
		t.Errorf("Delete() after Close error = %v, want ErrClosed", err)
	}
	if _, err := store.Exists(ctx, "key"); !errors.Is(err, cache.ErrClosed) {
		t.Errorf("Exists() after Close error = %v, want ErrClosed", err)
	}
	if _, err := store.Expire(ctx, "key", time.Minute); !errors.Is(err, cache.ErrClosed) {
		t.Errorf("Expire() after Close error = %v, want ErrClosed", err)
	}
	if _, err := store.TTL(ctx, "key"); !errors.Is(err, cache.ErrClosed) {
		t.Errorf("TTL() after Close error = %v, want ErrClosed", err)
	}
	if _, err := store.Clear(ctx); !errors.Is(err, cache.ErrClosed) {
		t.Errorf("Clear() after Close error = %v, want ErrClosed", err)
	}
	if err := store.Remember(ctx, "key", time.Minute, func(context.Context) (any, error) {
		t.Error("loader ran after Close")
		return nil, nil
	}, &out); !errors.Is(err, cache.ErrClosed) {
		t.Errorf("Remember() after Close error = %v, want ErrClosed", err)
	}
	if err := store.Ping(ctx); !errors.Is(err, cache.ErrClosed) {
		t.Errorf("Ping() after Close error = %v, want ErrClosed", err)
	}
}

func TestFailOpenDegradesOutages(t *testing.T) {
	options := testOptions()
	options.FailOpen = true
	store, err := Open(options)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	if err := store.Set(ctx, "key", "value", time.Minute); err != nil {
		t.Fatalf("Set() error = %v, want a degraded no-op", err)
	}

	var out string
	if err := store.Get(ctx, "key", &out); !errors.Is(err, cache.ErrMiss) {
		t.Errorf("Get() error = %v, want ErrMiss", err)
	}
	if ok, err := store.Exists(ctx, "key"); err != nil || ok {
		t.Errorf("Exists() = %v, %v; want false, nil", ok, err)
	}
	if deleted, err := store.Delete(ctx, "key"); err != nil || deleted {
		t.Errorf("Delete() = %v, %v; want false, nil", deleted, err)
	}
	if updated, err := store.Expire(ctx, "key", time.Minute); err != nil || updated {
		t.Errorf("Expire() = %v, %v; want false, nil", updated, err)
	}
	if ttl, err := store.TTL(ctx, "key"); !errors.Is(err, cache.ErrMiss) || ttl != 0 {
		t.Errorf("TTL() = %s, %v; want 0, ErrMiss", ttl, err)
	}
	if deleted, err := store.Clear(ctx); err != nil || deleted != 0 {
		t.Errorf("Clear() = %d, %v; want 0, nil", deleted, err)
	}

	loads := 0
	var remembered string
	err = store.Remember(ctx, "remembered", time.Minute, func(context.Context) (any, error) {
		loads++
		return "generated", nil
	}, &remembered)
	if err != nil {
		t.Fatalf("Remember() error = %v, want the loaded value despite the outage", err)
	}
	if remembered != "generated" {
		t.Errorf("Remember() value = %q, want %q", remembered, "generated")
	}
	if loads != 1 {
		t.Errorf("loader calls = %d, want 1", loads)
	}

	if err := store.Ping(ctx); !errors.Is(err, cache.ErrUnavailable) {
		t.Errorf("Ping() error = %v, want ErrUnavailable (health checks never degrade)", err)
	}
}

func TestFailClosedPropagatesOutages(t *testing.T) {
	options := testOptions()
	options.FailOpen = false
	store, err := Open(options)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	var out string
	if err := store.Set(ctx, "key", "value", time.Minute); !errors.Is(err, cache.ErrUnavailable) {
		t.Errorf("Set() error = %v, want ErrUnavailable", err)
	}
	if err := store.Get(ctx, "key", &out); !errors.Is(err, cache.ErrUnavailable) {
		t.Errorf("Get() error = %v, want ErrUnavailable", err)
	}
	if _, err := store.Exists(ctx, "key"); !errors.Is(err, cache.ErrUnavailable) {
		t.Errorf("Exists() error = %v, want ErrUnavailable", err)
	}
	if _, err := store.Delete(ctx, "key"); !errors.Is(err, cache.ErrUnavailable) {
		t.Errorf("Delete() error = %v, want ErrUnavailable", err)
	}
	if _, err := store.Expire(ctx, "key", time.Minute); !errors.Is(err, cache.ErrUnavailable) {
		t.Errorf("Expire() error = %v, want ErrUnavailable", err)
	}
	if _, err := store.TTL(ctx, "key"); !errors.Is(err, cache.ErrUnavailable) {
		t.Errorf("TTL() error = %v, want ErrUnavailable", err)
	}
	if _, err := store.Clear(ctx); !errors.Is(err, cache.ErrUnavailable) {
		t.Errorf("Clear() error = %v, want ErrUnavailable", err)
	}

	loads := 0
	err = store.Remember(ctx, "key", time.Minute, func(context.Context) (any, error) {
		loads++
		return "value", nil
	}, &out)
	if !errors.Is(err, cache.ErrUnavailable) {
		t.Errorf("Remember() error = %v, want ErrUnavailable", err)
	}
	if loads != 0 {
		t.Errorf("loader calls = %d, want 0 when fail-closed", loads)
	}
}

func TestInvalidInputsAreNotDegraded(t *testing.T) {
	options := testOptions()
	options.FailOpen = true
	store, err := Open(options)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	var out string
	if err := store.Get(ctx, "", &out); !errors.Is(err, cache.ErrInvalidKey) {
		t.Errorf("Get(empty key) error = %v, want ErrInvalidKey", err)
	}
	if err := store.Get(ctx, "key", nil); !errors.Is(err, cache.ErrInvalidDestination) {
		t.Errorf("Get(nil destination) error = %v, want ErrInvalidDestination", err)
	}
	if err := store.Set(ctx, "key", "value", time.Microsecond); !errors.Is(err, cache.ErrInvalidTTL) {
		t.Errorf("Set(sub-millisecond TTL) error = %v, want ErrInvalidTTL", err)
	}
	if err := store.Set(ctx, "key", make(chan int), time.Minute); err == nil {
		t.Error("Set(channel) error = nil, want an encoding error")
	}
	if err := store.Remember(ctx, "key", time.Minute, nil, &out); err == nil {
		t.Error("Remember(nil loader) error = nil, want an error")
	}
	if _, err := store.WithNamespace("Bad Namespace"); !errors.Is(err, cache.ErrInvalidNamespace) {
		t.Errorf("WithNamespace() error = %v, want ErrInvalidNamespace", err)
	}
}

func TestNamespacePrefixes(t *testing.T) {
	store, err := Open(testOptions())
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer store.Close()

	full, err := store.key("user:42")
	if err != nil {
		t.Fatalf("key() error = %v", err)
	}
	if want := "sports-test:user:42"; full != want {
		t.Errorf("key() = %q, want %q", full, want)
	}

	child, err := store.WithNamespace("auth")
	if err != nil {
		t.Fatalf("WithNamespace() error = %v", err)
	}
	scoped := child.(*Store)
	if got, want := scoped.prefix, "sports-test:auth:"; got != want {
		t.Errorf("child prefix = %q, want %q", got, want)
	}

	nested, err := scoped.WithNamespace("sessions")
	if err != nil {
		t.Fatalf("nested WithNamespace() error = %v", err)
	}
	if got, want := nested.(*Store).prefix, "sports-test:auth:sessions:"; got != want {
		t.Errorf("nested prefix = %q, want %q", got, want)
	}
}
