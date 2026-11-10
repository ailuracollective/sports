package idempotency

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
)

type contextCheckingStore struct {
	*fakeStore
	completeContextErr error
	releaseContextErr  error
}

func (s *contextCheckingStore) Complete(ctx context.Context, key, owner string, response cache.IdempotencyRecord, ttl time.Duration) (bool, error) {
	s.completeContextErr = ctx.Err()
	if _, ok := ctx.Deadline(); !ok {
		return false, errors.New("completion context has no deadline")
	}
	return s.fakeStore.Complete(ctx, key, owner, response, ttl)
}

func (s *contextCheckingStore) Release(ctx context.Context, key, owner string) (bool, error) {
	s.releaseContextErr = ctx.Err()
	if _, ok := ctx.Deadline(); !ok {
		return false, errors.New("release context has no deadline")
	}
	return s.fakeStore.Release(ctx, key, owner)
}

func TestExecuteCompletesAfterRequestCancellation(t *testing.T) {
	store := &contextCheckingStore{fakeStore: newFakeStore()}
	service := testService(t, store, Options{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	result, err := service.Execute(ctx, testRequest(), func(operationCtx context.Context) (Response, error) {
		cancel()
		if !errors.Is(operationCtx.Err(), context.Canceled) {
			t.Fatalf("operation context error = %v, want canceled", operationCtx.Err())
		}
		return okResponse(), nil
	})
	if err != nil || !result.Retained {
		t.Fatalf("result = %+v, error = %v, want retained", result, err)
	}
	if store.completeContextErr != nil {
		t.Fatalf("completion inherited cancellation: %v", store.completeContextErr)
	}
}

func TestExecuteReleasesAfterRequestCancellation(t *testing.T) {
	store := &contextCheckingStore{fakeStore: newFakeStore()}
	service := testService(t, store, Options{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	result, err := service.Execute(ctx, testRequest(), func(operationCtx context.Context) (Response, error) {
		cancel()
		return Response{Status: 500}, nil
	})
	if err != nil || result.Decision != DecisionExecuted {
		t.Fatalf("result = %+v, error = %v", result, err)
	}
	if store.releaseContextErr != nil || store.stored() != 0 {
		t.Fatalf("release cancellation = %v, reservations = %d", store.releaseContextErr, store.stored())
	}
}

func TestExecutePreservesOperationDeadline(t *testing.T) {
	store := &contextCheckingStore{fakeStore: newFakeStore()}
	service := testService(t, store, Options{})
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()

	result, err := service.Execute(ctx, testRequest(), func(operationCtx context.Context) (Response, error) {
		<-operationCtx.Done()
		return Response{Status: 503}, nil
	})
	if err != nil || result.Decision != DecisionExecuted {
		t.Fatalf("result = %+v, error = %v", result, err)
	}
	if store.releaseContextErr != nil {
		t.Fatalf("release inherited deadline: %v", store.releaseContextErr)
	}
}
