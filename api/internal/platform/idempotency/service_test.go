package idempotency

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"testing"
	"time"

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

func (f *fakeStore) Renew(_ context.Context, key, owner string, _ time.Duration) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	current, ok := f.records[key]
	return ok && current.State == cache.IdempotencyProcessing && current.Owner == owner, nil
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
