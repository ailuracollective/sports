package idempotency

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
)

func TestExecuteDegradesWhenCompletionFails(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(*fakeStore)
	}{
		{name: "storage error", setup: func(f *fakeStore) { f.completeErr = cache.ErrUnavailable }},
		{name: "lost reservation", setup: func(f *fakeStore) { f.refuseComplete = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := newFakeStore()
			tc.setup(store)
			service := testService(t, store, Options{})

			calls := 0
			result, err := service.Execute(context.Background(), testRequest(), func(context.Context) (Response, error) {
				calls++
				return okResponse(), nil
			})
			if err != nil {
				t.Fatalf("execute returned an error after the operation succeeded: %v", err)
			}
			if calls != 1 {
				t.Fatalf("operation calls = %d, want 1", calls)
			}
			if result.Decision != DecisionExecuted || result.Retained {
				t.Fatalf("result = %+v, want executed and not retained", result)
			}
		})
	}
}

func TestExecuteDegradesOnUnretainableResponse(t *testing.T) {
	for _, tc := range []struct {
		name     string
		options  Options
		response Response
	}{
		{name: "status below range", response: Response{Status: 99}},
		{name: "status above range", response: Response{Status: 600}},
		{name: "body too large", options: Options{MaxResponseBodyBytes: 4}, response: Response{Status: 201, Body: []byte("12345")}},
		{
			name:     "header with control character",
			response: Response{Status: 201, Headers: map[string]string{"Content-Type": "application/json\r\nX-Injected: 1"}},
		},
		{
			name:     "header too long",
			response: Response{Status: 201, Headers: map[string]string{"Content-Type": strings.Repeat("a", maxHeaderValueBytes+1)}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			logger := zerolog.New(&output).Level(zerolog.DebugLevel)
			tc.options.Logger = &logger

			store := newFakeStore()
			service := testService(t, store, tc.options)

			result, err := service.Execute(context.Background(), testRequest(), func(context.Context) (Response, error) {
				return tc.response, nil
			})
			if err != nil {
				t.Fatalf("Execute returned an error after the operation succeeded: %v", err)
			}
			if result.Decision != DecisionExecuted || result.Retained {
				t.Fatalf("result = %+v, want executed and not retained", result)
			}
			if store.stored() != 0 {
				t.Fatal("unretainable response left a reservation behind")
			}
			if !strings.Contains(output.String(), "idempotency: response not retained") {
				t.Errorf("logs do not report the retention failure: %s", output.String())
			}
		})
	}
}

func TestExecuteReplayFailsOnCorruptStoredResponse(t *testing.T) {
	store := newFakeStore()
	service := testService(t, store, Options{MaxResponseBodyBytes: 4})
	request := testRequest()
	stored := completedRecord(request, okResponse())
	stored.Body = []byte("larger than the retention limit")
	store.records[request.storageKey()] = stored

	_, err := service.Execute(context.Background(), request, func(context.Context) (Response, error) {
		t.Error("operation ran on replay")
		return okResponse(), nil
	})
	if !errors.Is(err, ErrStorage) || !errors.Is(err, ErrInvalidResponse) {
		t.Fatalf("error = %v, want ErrStorage wrapping ErrInvalidResponse", err)
	}
}

func TestExecuteDropsHeadersOutsideTheAllowlist(t *testing.T) {
	store := newFakeStore()
	service := testService(t, store, Options{})

	_, err := service.Execute(context.Background(), testRequest(), func(context.Context) (Response, error) {
		return Response{
			Status: 201,
			Headers: map[string]string{
				"Content-Type":   "application/vnd.api+json",
				"Location":       "/api/teams/1",
				"Set-Cookie":     "session=secret",
				"Authorization":  "Bearer secret",
				"X-Request-ID":   "request-1",
				"Cache-Control":  "private",
				"Content-Length": "42",
			},
		}, nil
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}

	record, ok := store.record(t, testRequest().storageKey())
	if !ok {
		t.Fatal("response was not stored")
	}
	if len(record.Headers) != 2 {
		t.Fatalf("stored headers = %v, want only Content-Type and Location", record.Headers)
	}
	for name := range record.Headers {
		if _, ok := replayableHeaders[name]; !ok {
			t.Fatalf("stored header %q is not replayable", name)
		}
	}
}

func TestExecuteRejectsInvalidRequest(t *testing.T) {
	for _, tc := range []struct {
		name    string
		options Options
		mutate  func(*Request)
		op      Operation
	}{
		{name: "empty key", mutate: func(r *Request) { r.Key = "" }},
		{name: "lower case method", mutate: func(r *Request) { r.Method = "post" }},
		{name: "missing actor", mutate: func(r *Request) { r.Actor = "" }},
		{name: "body too large", options: Options{MaxRequestBodyBytes: 4}, mutate: func(r *Request) { r.Body = []byte("12345") }},
		{name: "nil operation", op: nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := newFakeStore()
			service := testService(t, store, tc.options)
			request := testRequest()
			if tc.mutate != nil {
				tc.mutate(&request)
			}

			operation := tc.op
			if tc.name != "nil operation" {
				operation = func(context.Context) (Response, error) { return okResponse(), nil }
			}

			_, err := service.Execute(context.Background(), request, operation)
			if !errors.Is(err, ErrInvalidRequest) {
				t.Fatalf("error = %v, want ErrInvalidRequest", err)
			}
			if store.claims != 0 {
				t.Fatalf("claims = %d, want 0", store.claims)
			}
		})
	}
}

func TestExecuteConcurrentIdenticalRequests(t *testing.T) {
	store := newFakeStore()
	service := testService(t, store, Options{})
	request := testRequest()

	const workers = 8
	var calls atomic.Int32
	results := make([]Result, workers)
	errs := make([]error, workers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results[i], errs[i] = service.Execute(context.Background(), request, func(context.Context) (Response, error) {
				calls.Add(1)
				time.Sleep(20 * time.Millisecond)
				return okResponse(), nil
			})
		}(i)
	}
	close(start)
	wg.Wait()

	executed := 0
	for i := range results {
		if errs[i] != nil {
			t.Fatalf("worker %d: %v", i, errs[i])
		}
		switch results[i].Decision {
		case DecisionExecuted:
			executed++
			if !results[i].Retained {
				t.Fatalf("worker %d executed without retaining", i)
			}
		case DecisionReplayed, DecisionConflict:
		default:
			t.Fatalf("worker %d: unexpected decision %v", i, results[i].Decision)
		}
	}
	if executed != 1 {
		t.Fatalf("executed = %d, want exactly 1", executed)
	}
	if calls.Load() != 1 {
		t.Fatalf("operation calls = %d, want exactly 1", calls.Load())
	}
}

func TestExecuteConcurrentDifferentRequests(t *testing.T) {
	store := newFakeStore()
	service := testService(t, store, Options{})

	first := testRequest()
	second := testRequest()
	second.Body = []byte(`{"name":"Beta"}`)

	var calls atomic.Int32
	results := make([]Result, 2)
	errs := make([]error, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i, request := range []Request{first, second} {
		wg.Add(1)
		go func(i int, request Request) {
			defer wg.Done()
			<-start
			results[i], errs[i] = service.Execute(context.Background(), request, func(context.Context) (Response, error) {
				calls.Add(1)
				return okResponse(), nil
			})
		}(i, request)
	}
	close(start)
	wg.Wait()

	for i := range errs {
		if errs[i] != nil {
			t.Fatalf("worker %d: %v", i, errs[i])
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("operation calls = %d, want exactly 1", calls.Load())
	}
	decisions := map[Decision]int{results[0].Decision: 1}
	decisions[results[1].Decision]++
	if decisions[DecisionExecuted] != 1 || decisions[DecisionMismatch] != 1 {
		t.Fatalf("decisions = %v, want one executed and one mismatch", decisions)
	}
}

func TestServiceDoesNotLogSensitiveData(t *testing.T) {
	var output bytes.Buffer
	logger := zerolog.New(&output).Level(zerolog.DebugLevel)

	store := newFakeStore()
	service := testService(t, store, Options{Logger: &logger})
	request := testRequest()

	secrets := []string{
		request.Key,
		request.Actor,
		string(request.Body),
		request.fingerprint(),
		"response-body-secret",
		"cookie-secret",
	}

	response := Response{
		Status: 201,
		Headers: map[string]string{
			"Content-Type":  "application/vnd.api+json",
			"Set-Cookie":    "session=cookie-secret",
			"Authorization": "Bearer cookie-secret",
		},
		Body: []byte(`{"secret":"response-body-secret"}`),
	}

	result, err := service.Execute(context.Background(), request, func(context.Context) (Response, error) {
		return response, nil
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !result.Retained {
		t.Fatal("response was not retained")
	}

	result, err = service.Execute(context.Background(), request, func(context.Context) (Response, error) {
		t.Error("operation ran on replay")
		return Response{}, nil
	})
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if result.Decision != DecisionReplayed {
		t.Fatalf("decision = %v, want replayed", result.Decision)
	}

	logged := output.String()
	if logged == "" {
		t.Fatal("expected decision logs")
	}
	for _, secret := range secrets {
		if strings.Contains(logged, secret) {
			t.Errorf("logs contain sensitive value %q: %s", secret, logged)
		}
	}
	if !strings.Contains(logged, request.Scope) {
		t.Errorf("logs do not include the endpoint scope: %s", logged)
	}
	if !strings.Contains(logged, DecisionReplayed.String()) {
		t.Errorf("logs do not include the replay decision: %s", logged)
	}
}

func TestNewServiceValidation(t *testing.T) {
	store := newFakeStore()
	lifecycle := testLifecycle(t)

	if _, err := NewService(nil, lifecycle, Options{}); err == nil {
		t.Fatal("expected an error for a nil store")
	}
	if _, err := NewService(store, nil, Options{}); err == nil {
		t.Fatal("expected an error for a nil lifecycle")
	}
	for _, tc := range []struct {
		name    string
		options Options
	}{
		{name: "negative lease ttl", options: Options{LeaseTTL: -time.Second}},
		{name: "persistent lease ttl", options: Options{LeaseTTL: cache.NoExpiration}},
		{name: "negative retention ttl", options: Options{RetentionTTL: -time.Second}},
		{name: "persistent retention ttl", options: Options{RetentionTTL: cache.NoExpiration}},
		{name: "negative request body limit", options: Options{MaxRequestBodyBytes: -1}},
		{name: "negative response body limit", options: Options{MaxResponseBodyBytes: -1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewService(store, lifecycle, tc.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	service, err := NewService(store, lifecycle, Options{})
	if err != nil {
		t.Fatalf("default options rejected: %v", err)
	}
	if service.leaseTTL != DefaultLeaseTTL ||
		service.retentionTTL != DefaultRetentionTTL ||
		service.maxRequestBodyBytes != DefaultMaxRequestBodyBytes ||
		service.maxResponseBodyBytes != DefaultMaxResponseBodyBytes {
		t.Fatalf("defaults not applied: lease=%s retention=%s request=%d response=%d",
			service.leaseTTL, service.retentionTTL, service.maxRequestBodyBytes, service.maxResponseBodyBytes)
	}
}

func httpStatusName(status int) string {
	switch status {
	case 302:
		return "redirect"
	case 400:
		return "bad request"
	case 404:
		return "not found"
	case 409:
		return "conflict"
	case 429:
		return "too many requests"
	case 500:
		return "internal error"
	case 503:
		return "unavailable"
	default:
		return "status"
	}
}

// TestExecuteReleasesTheReservationWhenTheOperationPanics proves a panicking
// operation cannot stick the key in processing state: the reservation is
// released and the panic still propagates.
func TestExecuteReleasesTheReservationWhenTheOperationPanics(t *testing.T) {
	store := newFakeStore()
	service := testService(t, store, Options{})
	request := testRequest()

	panicked := func() (recovered any) {
		defer func() { recovered = recover() }()
		_, _ = service.Execute(context.Background(), request, func(context.Context) (Response, error) {
			panic("boom")
		})
		return nil
	}()
	if panicked == nil {
		t.Fatal("the panic did not propagate out of the service")
	}

	if _, ok := store.record(t, request.storageKey()); ok {
		t.Fatal("the reservation survived the panicking operation")
	}

	// With the reservation gone, the next identical request runs again.
	result, err := service.Execute(context.Background(), request, func(context.Context) (Response, error) {
		return okResponse(), nil
	})
	if err != nil {
		t.Fatalf("execute after panic: %v", err)
	}
	if result.Decision != DecisionExecuted {
		t.Fatalf("decision = %s, want executed", result.Decision)
	}
}
