package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestLimiterFixedWindow(t *testing.T) {
	now := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	limiter := NewLimiter(RateLimitConfig{
		Requests: 2,
		Window:   time.Minute,
		Now:      func() time.Time { return now },
	})

	for i := 0; i < 2; i++ {
		if allowed, _ := limiter.Allow(context.Background(), "ip:1"); !allowed {
			t.Fatalf("request %d denied, want allowed", i+1)
		}
	}

	allowed, retryAfter := limiter.Allow(context.Background(), "ip:1")
	if allowed {
		t.Fatal("request over the limit was allowed")
	}
	if retryAfter <= 0 || retryAfter > time.Minute {
		t.Fatalf("retryAfter = %s, want within the window", retryAfter)
	}

	if allowed, _ := limiter.Allow(context.Background(), "ip:2"); !allowed {
		t.Error("a different key was denied")
	}

	now = now.Add(30 * time.Second)
	if allowed, _ := limiter.Allow(context.Background(), "ip:1"); allowed {
		t.Error("key was allowed before the window ended")
	}

	now = now.Add(30 * time.Second)
	if allowed, _ := limiter.Allow(context.Background(), "ip:1"); !allowed {
		t.Error("key was denied after the window ended")
	}
}

func TestLimiterFailsClosedWhenMisconfigured(t *testing.T) {
	limiter := NewLimiter(RateLimitConfig{Requests: 0, Window: time.Minute})
	if allowed, _ := limiter.Allow(context.Background(), "ip:1"); allowed {
		t.Error("misconfigured limiter allowed a request")
	}
}

func TestLimiterConcurrent(t *testing.T) {
	limiter := NewLimiter(RateLimitConfig{Requests: 100, Window: time.Hour})

	var allowed atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, _ := limiter.Allow(context.Background(), "shared"); ok {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()

	if got, want := allowed.Load(), int64(100); got != want {
		t.Errorf("allowed = %d, want %d", got, want)
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := NewLimiter(RateLimitConfig{Requests: 1, Window: time.Minute})
	router := gin.New()
	router.GET("/limited", RateLimit(limiter, ClientIPKey), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	request := func(addr string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/limited", nil)
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	if rec := request("203.0.113.10:1234"); rec.Code != http.StatusOK {
		t.Fatalf("first status = %d, want %d", rec.Code, http.StatusOK)
	}

	rec := request("203.0.113.10:1234")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second status = %d, want %d", rec.Code, http.StatusTooManyRequests)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("Retry-After header is empty")
	}
	if got, want := rec.Header().Get("Content-Type"), MediaType; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}

	var body struct {
		Errors []struct {
			Code string `json:"code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(body.Errors) != 1 || body.Errors[0].Code != "rate_limited" {
		t.Fatalf("errors = %+v, want rate_limited", body.Errors)
	}

	if rec := request("203.0.113.11:1234"); rec.Code != http.StatusOK {
		t.Errorf("other address status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestTooManyRequestsRoundsRetryAfter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)

	TooManyRequests(c, 200*time.Millisecond)

	if got, want := rec.Header().Get("Retry-After"), "1"; got != want {
		t.Errorf("Retry-After = %q, want %q", got, want)
	}
}
