package cache

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestResolveTTL(t *testing.T) {
	tests := []struct {
		name       string
		ttl        time.Duration
		defaultTTL time.Duration
		want       time.Duration
		wantErr    error
	}{
		{name: "default", ttl: DefaultTTL, defaultTTL: 5 * time.Minute, want: 5 * time.Minute},
		{name: "override", ttl: time.Minute, defaultTTL: 5 * time.Minute, want: time.Minute},
		{name: "no expiration", ttl: NoExpiration, defaultTTL: 5 * time.Minute, want: NoExpiration},
		{name: "millisecond", ttl: time.Millisecond, defaultTTL: 5 * time.Minute, want: time.Millisecond},
		{name: "sub-millisecond", ttl: time.Microsecond, wantErr: ErrInvalidTTL},
		{name: "sub-millisecond default", ttl: DefaultTTL, defaultTTL: time.Microsecond, wantErr: ErrInvalidTTL},
		{name: "zero default", ttl: DefaultTTL, defaultTTL: 0, wantErr: ErrInvalidTTL},
		{name: "negative", ttl: -2 * time.Second, wantErr: ErrInvalidTTL},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ResolveTTL(tt.ttl, tt.defaultTTL)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ResolveTTL() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ResolveTTL() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("ResolveTTL() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestValidateNamespace(t *testing.T) {
	tests := []struct {
		name      string
		namespace string
		wantErr   bool
	}{
		{name: "simple", namespace: "sports"},
		{name: "digits and separators", namespace: "sports-2.prod_us"},
		{name: "empty", namespace: "", wantErr: true},
		{name: "uppercase", namespace: "Sports", wantErr: true},
		{name: "leading separator", namespace: "-sports", wantErr: true},
		{name: "colon", namespace: "sports:auth", wantErr: true},
		{name: "glob", namespace: "sports*", wantErr: true},
		{name: "too long", namespace: strings.Repeat("a", MaxNamespaceLength+1), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateNamespace(tt.namespace)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidNamespace) {
					t.Fatalf("ValidateNamespace() error = %v, want ErrInvalidNamespace", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateNamespace() error = %v", err)
			}
		})
	}
}

func TestJoinNamespace(t *testing.T) {
	got, err := JoinNamespace("sports", "auth")
	if err != nil {
		t.Fatalf("JoinNamespace() error = %v", err)
	}
	if want := "sports:auth"; got != want {
		t.Errorf("JoinNamespace() = %q, want %q", got, want)
	}

	if _, err := JoinNamespace("sports", "auth:sessions"); !errors.Is(err, ErrInvalidNamespace) {
		t.Fatalf("JoinNamespace() error = %v, want ErrInvalidNamespace", err)
	}
}

func TestValidateNamespacePath(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{name: "single", path: "sports"},
		{name: "nested", path: "sports:auth:sessions"},
		{name: "empty", path: "", wantErr: true},
		{name: "empty segment", path: "sports::auth", wantErr: true},
		{name: "uppercase segment", path: "sports:Auth", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateNamespacePath(tt.path)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidNamespace) {
					t.Fatalf("ValidateNamespacePath() error = %v, want ErrInvalidNamespace", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateNamespacePath() error = %v", err)
			}
		})
	}
}

func TestValidateKey(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		wantErr bool
	}{
		{name: "simple", key: "user:42"},
		{name: "unicode", key: "usuario-ñ"},
		{name: "empty", key: "", wantErr: true},
		{name: "control", key: "bad\nkey", wantErr: true},
		{name: "delete", key: "bad\x7fkey", wantErr: true},
		{name: "too long", key: strings.Repeat("k", MaxKeyLength+1), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateKey(tt.key)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidKey) {
					t.Fatalf("ValidateKey() error = %v, want ErrInvalidKey", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateKey() error = %v", err)
			}
		})
	}
}

func TestIsUnavailable(t *testing.T) {
	if !IsUnavailable(ErrUnavailable) {
		t.Error("IsUnavailable(ErrUnavailable) = false, want true")
	}
	if IsUnavailable(ErrMiss) || IsUnavailable(ErrClosed) || IsUnavailable(ErrInvalidKey) {
		t.Error("IsUnavailable() accepted a non-outage error")
	}
}

func TestGetHelper(t *testing.T) {
	store := newMemoryStore()
	ctx := context.Background()

	if _, err := Get[string](ctx, store, "missing"); !errors.Is(err, ErrMiss) {
		t.Fatalf("Get() error = %v, want ErrMiss", err)
	}

	store.values["greeting"] = "hello"
	got, err := Get[string](ctx, store, "greeting")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got != "hello" {
		t.Errorf("Get() = %q, want %q", got, "hello")
	}
}

func TestRememberHelper(t *testing.T) {
	store := newMemoryStore()
	ctx := context.Background()

	loads := 0
	load := func(context.Context) (string, error) {
		loads++
		return "generated", nil
	}

	got, err := Remember(ctx, store, "key", time.Minute, load)
	if err != nil {
		t.Fatalf("Remember() error = %v", err)
	}
	if got != "generated" {
		t.Errorf("Remember() = %q, want %q", got, "generated")
	}
	if loads != 1 {
		t.Fatalf("loader calls = %d, want 1", loads)
	}

	got, err = Remember(ctx, store, "key", time.Minute, load)
	if err != nil {
		t.Fatalf("Remember() second error = %v", err)
	}
	if got != "generated" {
		t.Errorf("Remember() second = %q, want %q", got, "generated")
	}
	if loads != 1 {
		t.Errorf("loader calls after cache hit = %d, want 1", loads)
	}
}

func TestRememberHelperLoaderError(t *testing.T) {
	store := newMemoryStore()
	wantErr := errors.New("load failed")

	_, err := Remember(context.Background(), store, "key", time.Minute, func(context.Context) (string, error) {
		return "", wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Remember() error = %v, want %v", err, wantErr)
	}
	if len(store.values) != 0 {
		t.Errorf("store has %d values after a loader error, want none", len(store.values))
	}
}

// memoryStore is a tiny Store used to exercise the typed helpers without a
// server; the Valkey adapter has its own tests.
type memoryStore struct {
	values map[string]any
}

func newMemoryStore() *memoryStore {
	return &memoryStore{values: make(map[string]any)}
}

func (m *memoryStore) Get(_ context.Context, key string, dst any) error {
	value, ok := m.values[key]
	if !ok {
		return ErrMiss
	}
	switch out := dst.(type) {
	case *string:
		*out = value.(string)
	default:
		return errors.New("unsupported destination")
	}
	return nil
}

func (m *memoryStore) Set(_ context.Context, key string, value any, _ time.Duration) error {
	m.values[key] = value
	return nil
}

func (m *memoryStore) Delete(_ context.Context, key string) (bool, error) {
	_, ok := m.values[key]
	delete(m.values, key)
	return ok, nil
}

func (m *memoryStore) Exists(_ context.Context, key string) (bool, error) {
	_, ok := m.values[key]
	return ok, nil
}

func (m *memoryStore) Expire(context.Context, string, time.Duration) (bool, error) {
	return true, nil
}

func (m *memoryStore) TTL(context.Context, string) (time.Duration, error) {
	return time.Minute, nil
}

func (m *memoryStore) Hit(context.Context, string, time.Duration) (int64, time.Duration, error) {
	return 0, 0, ErrUnavailable
}

func (m *memoryStore) Clear(context.Context) (int64, error) {
	count := int64(len(m.values))
	clear(m.values)
	return count, nil
}

func (m *memoryStore) Remember(ctx context.Context, key string, ttl time.Duration, load func(context.Context) (any, error), dst any) error {
	if err := m.Get(ctx, key, dst); err == nil {
		return nil
	}
	value, err := load(ctx)
	if err != nil {
		return err
	}
	if err := m.Set(ctx, key, value, ttl); err != nil {
		return err
	}
	return m.Get(ctx, key, dst)
}

func (m *memoryStore) WithNamespace(string) (Store, error) {
	return m, nil
}

func (m *memoryStore) Ping(context.Context) error {
	return nil
}

func (m *memoryStore) Close() error {
	return nil
}
