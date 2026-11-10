package sqlite_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox"
)

// TestStaleClaimCannotFinalizeNewClaim is a regression test for issue #91.
// The first claim must lose authority once a second worker reclaims the job.
func TestStaleClaimCannotFinalizeNewClaim(t *testing.T) {
	store, db, _ := newStore(t)
	ctx := context.Background()
	id := enqueueAndClaim(t, store)

	first, err := store.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get(first claim): %v", err)
	}
	ageClaim(t, db, id, time.Now().Add(-time.Hour))
	if _, err := store.ReclaimStale(ctx, time.Now().Add(-time.Minute)); err != nil {
		t.Fatalf("ReclaimStale(): %v", err)
	}
	second, err := store.Claim(ctx, 1)
	if err != nil || len(second) != 1 {
		t.Fatalf("Claim(second): %v, jobs=%d", err, len(second))
	}
	if second[0].Attempts <= first.Attempts {
		t.Fatalf("claim version did not advance: %d -> %d", first.Attempts, second[0].Attempts)
	}

	// Until claim ownership is part of the transition contract, this exposes
	// the bug: a stale worker can mark the newer worker's job as sent.
	if err := store.MarkSent(ctx, first.ID, first.Attempts); !errors.Is(err, outbox.ErrInvalidTransition) {
		t.Fatalf("stale MarkSent() = %v, want rejected stale claim", err)
	}
}
