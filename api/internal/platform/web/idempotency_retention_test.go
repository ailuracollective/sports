package web

import (
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/idempotency"
)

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
