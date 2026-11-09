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
	"github.com/ailuracollective/sports/api/internal/platform/statemachine"
	"github.com/ailuracollective/sports/api/internal/platform/statemachine/looplab"
)

// fakeStore is an in-memory cache.IdempotencyStore with the same ownership and
// state rules as the Valkey adapter, plus injectable failures.
type fakeStore struct {
	mu      sync.Mutex
	records map[string]cache.IdempotencyRecord

	claimErr    error
	readErr     error
	completeErr error
	releaseErr  error

	// claimMisses makes the next Claim calls report a lost race without
	// storing anything, simulating a lease that expires immediately.
	claimMisses int
	// refuseComplete makes Complete report a lost reservation.
	refuseComplete bool

	claims      int
	reads       int
	completions int
	releases    int
}

func newFakeStore() *fakeStore {
	return &fakeStore{records: make(map[string]cache.IdempotencyRecord)}
}

func (f *fakeStore) Claim(_ context.Context, key, owner, fingerprint string, _ time.Duration) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.claims++
	if f.claimErr != nil {
		return false, f.claimErr
	}
	if f.claimMisses > 0 {
		f.claimMisses--
		return false, nil
	}
	if _, ok := f.records[key]; ok {
		return false, nil
	}
	f.records[key] = cache.IdempotencyRecord{
		State:       cache.IdempotencyProcessing,
		Owner:       owner,
		Fingerprint: fingerprint,
	}
	return true, nil
}

func (f *fakeStore) Read(_ context.Context, key string) (cache.IdempotencyRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reads++
	if f.readErr != nil {
		return cache.IdempotencyRecord{}, f.readErr
	}
	record, ok := f.records[key]
	if !ok {
		return cache.IdempotencyRecord{}, cache.ErrMiss
	}
	return record, nil
}

func (f *fakeStore) Complete(_ context.Context, key, owner string, response cache.IdempotencyRecord, _ time.Duration) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.completions++
	if f.completeErr != nil {
		return false, f.completeErr
	}
	if f.refuseComplete {
		return false, nil
	}
	current, ok := f.records[key]
	if !ok || current.State != cache.IdempotencyProcessing || current.Owner != owner {
		return false, nil
	}
	response.State = cache.IdempotencyCompleted
	response.Owner = owner
	response.Fingerprint = current.Fingerprint
	f.records[key] = response
	return true, nil
}

func (f *fakeStore) Release(_ context.Context, key, owner string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.releases++
	if f.releaseErr != nil {
		return false, f.releaseErr
	}
	current, ok := f.records[key]
	if !ok || current.State != cache.IdempotencyProcessing || current.Owner != owner {
		return false, nil
	}
	delete(f.records, key)
	return true, nil
}

func (f *fakeStore) record(t *testing.T, key string) (cache.IdempotencyRecord, bool) {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	record, ok := f.records[key]
	return record, ok
}

func (f *fakeStore) stored() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.records)
}

func testLifecycle(t *testing.T) *Lifecycle {
	t.Helper()
	registry := statemachine.NewRegistry()
	if err := registry.Register(Definition()); err != nil {
		t.Fatalf("register definition: %v", err)
	}
	registry.Freeze()
	machines, err := looplab.NewService(registry)
	if err != nil {
		t.Fatalf("build state machine service: %v", err)
	}
	lifecycle, err := NewLifecycle(machines)
	if err != nil {
		t.Fatalf("build lifecycle: %v", err)
	}
	return lifecycle
}

func testService(t *testing.T, store cache.IdempotencyStore, options Options) *Service {
	t.Helper()
	service, err := NewService(store, testLifecycle(t), options)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	return service
}

func okResponse() Response {
	return Response{
		Status:  201,
		Headers: map[string]string{"Content-Type": "application/vnd.api+json"},
		Body:    []byte(`{"data":{"type":"teams","id":"1"}}`),
	}
}

func completedRecord(request Request, response Response) cache.IdempotencyRecord {
	return cache.IdempotencyRecord{
		State:       cache.IdempotencyCompleted,
		Fingerprint: request.fingerprint(),
		Status:      response.Status,
		Headers:     response.Headers,
		Body:        response.Body,
	}
}

func TestExecuteFirstRequestRetainsResponse(t *testing.T) {
	store := newFakeStore()
	service := testService(t, store, Options{})
	request := testRequest()

	calls := 0
	result, err := service.Execute(context.Background(), request, func(context.Context) (Response, error) {
		calls++
		return okResponse(), nil
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if calls != 1 {
		t.Fatalf("operation calls = %d, want 1", calls)
	}
	if result.Decision != DecisionExecuted || !result.Retained {
		t.Fatalf("result = %+v, want executed and retained", result)
	}

	record, ok := store.record(t, request.storageKey())
	if !ok {
		t.Fatal("response was not stored")
	}
	if record.State != cache.IdempotencyCompleted {
		t.Errorf("state = %q, want completed", record.State)
	}
	if record.Fingerprint != request.fingerprint() {
		t.Errorf("fingerprint = %q, want the request fingerprint", record.Fingerprint)
	}
	if record.Status != 201 || !bytes.Equal(record.Body, okResponse().Body) {
		t.Errorf("stored response = %d %q", record.Status, record.Body)
	}
	if record.Headers["Content-Type"] != "application/vnd.api+json" {
		t.Errorf("stored headers = %v", record.Headers)
	}
}

func TestExecuteReplaysCompletedResponse(t *testing.T) {
	store := newFakeStore()
	service := testService(t, store, Options{})
	request := testRequest()
	store.records[request.storageKey()] = completedRecord(request, okResponse())

	calls := 0
	result, err := service.Execute(context.Background(), request, func(context.Context) (Response, error) {
		calls++
		return Response{}, errors.New("must not run")
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if calls != 0 {
		t.Fatalf("operation calls = %d, want 0", calls)
	}
	if result.Decision != DecisionReplayed {
		t.Fatalf("decision = %v, want replayed", result.Decision)
	}
	if result.Response.Status != 201 || !bytes.Equal(result.Response.Body, okResponse().Body) {
		t.Fatalf("replayed response = %+v", result.Response)
	}
	if result.Response.Headers["Content-Type"] != "application/vnd.api+json" {
		t.Fatalf("replayed headers = %v", result.Response.Headers)
	}

	// The replay must be a copy: mutating it cannot corrupt the stored record.
	result.Response.Body[0] = 'x'
	result.Response.Headers["Content-Type"] = "text/plain"
	record, _ := store.record(t, request.storageKey())
	if record.Body[0] == 'x' || record.Headers["Content-Type"] != "application/vnd.api+json" {
		t.Fatal("replay aliased the stored record")
	}
}

func TestExecuteReportsConflictWhileInProgress(t *testing.T) {
	store := newFakeStore()
	service := testService(t, store, Options{})
	request := testRequest()
	store.records[request.storageKey()] = cache.IdempotencyRecord{
		State:       cache.IdempotencyProcessing,
		Owner:       "another-attempt",
		Fingerprint: request.fingerprint(),
	}

	calls := 0
	result, err := service.Execute(context.Background(), request, func(context.Context) (Response, error) {
		calls++
		return okResponse(), nil
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if calls != 0 {
		t.Fatalf("operation calls = %d, want 0", calls)
	}
	if result.Decision != DecisionConflict {
		t.Fatalf("decision = %v, want conflict", result.Decision)
	}
}

func TestExecuteReportsMismatchForDifferentRequest(t *testing.T) {
	for _, state := range []cache.IdempotencyState{cache.IdempotencyCompleted, cache.IdempotencyProcessing} {
		t.Run(string(state), func(t *testing.T) {
			store := newFakeStore()
			service := testService(t, store, Options{})
			request := testRequest()
			other := testRequest()
			other.Body = []byte(`{"name":"Beta"}`)

			record := completedRecord(other, okResponse())
			record.State = state
			store.records[request.storageKey()] = record

			calls := 0
			result, err := service.Execute(context.Background(), request, func(context.Context) (Response, error) {
				calls++
				return okResponse(), nil
			})
			if err != nil {
				t.Fatalf("execute: %v", err)
			}
			if calls != 0 {
				t.Fatalf("operation calls = %d, want 0", calls)
			}
			if result.Decision != DecisionMismatch {
				t.Fatalf("decision = %v, want mismatch", result.Decision)
			}
			if result.Response.Status != 0 {
				t.Fatalf("mismatch returned a response: %+v", result.Response)
			}
		})
	}
}

func TestExecuteReleasesUnsuccessfulResponse(t *testing.T) {
	for _, status := range []int{400, 404, 409, 429, 500, 503, 302} {
		t.Run(httpStatusName(status), func(t *testing.T) {
			store := newFakeStore()
			service := testService(t, store, Options{})
			request := testRequest()

			result, err := service.Execute(context.Background(), request, func(context.Context) (Response, error) {
				return Response{Status: status, Body: []byte("failed")}, nil
			})
			if err != nil {
				t.Fatalf("execute: %v", err)
			}
			if result.Decision != DecisionExecuted || result.Retained {
				t.Fatalf("result = %+v, want executed and not retained", result)
			}
			if store.stored() != 0 {
				t.Fatal("unsuccessful response left a reservation behind")
			}
		})
	}
}

func TestExecuteDoesNotApplyRetentionLimitsToUnsuccessfulResponses(t *testing.T) {
	store := newFakeStore()
	service := testService(t, store, Options{MaxResponseBodyBytes: 4})

	result, err := service.Execute(context.Background(), testRequest(), func(context.Context) (Response, error) {
		return Response{Status: 500, Body: []byte("much larger than the retention limit")}, nil
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if result.Decision != DecisionExecuted || result.Retained {
		t.Fatalf("result = %+v, want executed and not retained", result)
	}
	if store.stored() != 0 {
		t.Fatal("unsuccessful response left a reservation behind")
	}
}

func TestExecuteReleasesOnOperationError(t *testing.T) {
	store := newFakeStore()
	service := testService(t, store, Options{})
	request := testRequest()
	operationErr := errors.New("business failure")

	result, err := service.Execute(context.Background(), request, func(context.Context) (Response, error) {
		return Response{}, operationErr
	})
	if !errors.Is(err, operationErr) {
		t.Fatalf("error = %v, want the operation error", err)
	}
	if result.Decision != 0 || result.Retained || result.Response.Status != 0 ||
		len(result.Response.Headers) != 0 || len(result.Response.Body) != 0 {
		t.Fatalf("result = %+v, want zero", result)
	}
	if store.stored() != 0 {
		t.Fatal("operation error left a reservation behind")
	}
}

func TestExecuteIgnoresReleaseFailureOnOperationError(t *testing.T) {
	store := newFakeStore()
	store.releaseErr = errors.New("release unavailable")
	service := testService(t, store, Options{})
	operationErr := errors.New("business failure")

	_, err := service.Execute(context.Background(), testRequest(), func(context.Context) (Response, error) {
		return Response{}, operationErr
	})
	if !errors.Is(err, operationErr) {
		t.Fatalf("error = %v, want the operation error", err)
	}
}

func TestExecuteFailsClosedOnClaimFailure(t *testing.T) {
	store := newFakeStore()
	store.claimErr = cache.ErrUnavailable
	service := testService(t, store, Options{})

	calls := 0
	_, err := service.Execute(context.Background(), testRequest(), func(context.Context) (Response, error) {
		calls++
		return okResponse(), nil
	})
	if !errors.Is(err, ErrStorage) || !errors.Is(err, cache.ErrUnavailable) {
		t.Fatalf("error = %v, want ErrStorage wrapping cache.ErrUnavailable", err)
	}
	if calls != 0 {
		t.Fatalf("operation calls = %d, want 0", calls)
	}
}

func TestExecuteFailsClosedOnReadFailure(t *testing.T) {
	store := newFakeStore()
	store.claimMisses = 1
	store.readErr = cache.ErrUnavailable
	service := testService(t, store, Options{})

	_, err := service.Execute(context.Background(), testRequest(), func(context.Context) (Response, error) {
		t.Error("operation ran without a reservation")
		return okResponse(), nil
	})
	if !errors.Is(err, ErrStorage) || !errors.Is(err, cache.ErrUnavailable) {
		t.Fatalf("error = %v, want ErrStorage wrapping cache.ErrUnavailable", err)
	}
}

func TestExecuteRetriesWhenReservationVanishes(t *testing.T) {
	store := newFakeStore()
	store.claimMisses = 1
	service := testService(t, store, Options{})

	result, err := service.Execute(context.Background(), testRequest(), func(context.Context) (Response, error) {
		return okResponse(), nil
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if result.Decision != DecisionExecuted || !result.Retained {
		t.Fatalf("result = %+v, want executed and retained", result)
	}
	if store.claims != 2 {
		t.Fatalf("claims = %d, want 2", store.claims)
	}
}

func TestExecuteFailsWhenReservationsKeepVanishing(t *testing.T) {
	store := newFakeStore()
	store.claimMisses = maxClaimAttempts
	service := testService(t, store, Options{})

	_, err := service.Execute(context.Background(), testRequest(), func(context.Context) (Response, error) {
		t.Error("operation ran without a reservation")
		return okResponse(), nil
	})
	if !errors.Is(err, ErrStorage) || !errors.Is(err, cache.ErrMiss) {
		t.Fatalf("error = %v, want ErrStorage wrapping cache.ErrMiss", err)
	}
	if store.claims != maxClaimAttempts {
		t.Fatalf("claims = %d, want %d", store.claims, maxClaimAttempts)
	}
}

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
