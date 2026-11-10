package idempotency

import (
	"context"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
)

func TestLeaseRenewalKeepsConcurrentRequestOut(t *testing.T) {
	store := newFakeStore()
	service := testService(t, store, Options{LeaseTTL: 30 * time.Millisecond})
	started := make(chan struct{})
	release := make(chan struct{})
	finished := make(chan error, 1)
	go func() {
		_, err := service.Execute(context.Background(), testRequest(), func(context.Context) (Response, error) {
			close(started)
			<-release
			return okResponse(), nil
		})
		finished <- err
	}()
	<-started
	time.Sleep(65 * time.Millisecond)
	result, err := service.Execute(context.Background(), testRequest(), func(context.Context) (Response, error) {
		t.Error("second operation executed during active lease")
		return okResponse(), nil
	})
	if err != nil || result.Decision != DecisionConflict {
		t.Errorf("second result = %+v, err = %v; want conflict", result, err)
	}
	close(release)
	if err := <-finished; err != nil {
		t.Fatalf("first operation: %v", err)
	}
}

func TestRenewRejectsStaleOwner(t *testing.T) {
	store := newFakeStore()
	ctx := context.Background()
	claimed, err := store.Claim(ctx, "key", "owner-1", "fingerprint", time.Second)
	if err != nil || !claimed {
		t.Fatalf("claim: %v, %v", claimed, err)
	}
	renewed, err := store.Renew(ctx, "key", "owner-2", time.Second)
	if err != nil || renewed {
		t.Fatalf("stale renewal: %v, %v", renewed, err)
	}
	renewed, err = store.Renew(ctx, "key", "owner-1", time.Second)
	if err != nil || !renewed {
		t.Fatalf("owned renewal: %v, %v", renewed, err)
	}
	_, _ = store.Complete(ctx, "key", "owner-1", cache.IdempotencyRecord{Status: 201}, time.Second)
	renewed, err = store.Renew(ctx, "key", "owner-1", time.Second)
	if err != nil || renewed {
		t.Fatalf("completed renewal: %v, %v", renewed, err)
	}
}
