package sqlite_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox/sqlite"
)

func TestReclaimStaleRequeuesAnInterruptedJob(t *testing.T) {
	store, db, _ := newStore(t)
	ctx := context.Background()
	id := enqueueAndClaim(t, store)
	ageClaim(t, db, id, time.Now().Add(-time.Hour))

	reclaimed, err := store.ReclaimStale(ctx, time.Now().UTC().Add(-time.Minute))
	if err != nil {
		t.Fatalf("ReclaimStale() error = %v", err)
	}
	if reclaimed != 1 {
		t.Fatalf("ReclaimStale() = %d, want 1", reclaimed)
	}

	job, err := store.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if job.State != outbox.StatePending {
		t.Fatalf("state = %q, want %q", job.State, outbox.StatePending)
	}
	if job.LastError != "lease expired" {
		t.Errorf("last error = %q, want %q", job.LastError, "lease expired")
	}

	// The recovered job is claimable again and consumes one more attempt.
	claimed, err := store.Claim(ctx, 1)
	if err != nil {
		t.Fatalf("Claim() error = %v", err)
	}
	if len(claimed) != 1 || claimed[0].ID != id || claimed[0].Attempts != 2 {
		t.Fatalf("Claim() = %+v, want job %s with 2 attempts", claimed, id)
	}
}

func TestReclaimStaleLeavesActiveAndPendingJobs(t *testing.T) {
	store, db, _ := newStore(t)
	ctx := context.Background()
	activeID := enqueueAndClaim(t, store)
	staleID := enqueueAndClaim(t, store)
	if _, err := store.Enqueue(ctx, outbox.Request{Message: testMessage("pending")}); err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	ageClaim(t, db, staleID, time.Now().Add(-time.Hour))

	reclaimed, err := store.ReclaimStale(ctx, time.Now().UTC().Add(-time.Minute))
	if err != nil {
		t.Fatalf("ReclaimStale() error = %v", err)
	}
	if reclaimed != 1 {
		t.Fatalf("ReclaimStale() = %d, want only the stale job", reclaimed)
	}

	active, err := store.Get(ctx, activeID)
	if err != nil {
		t.Fatalf("Get(active) error = %v", err)
	}
	if active.State != outbox.StateSending {
		t.Errorf("active state = %q, want it left in %q", active.State, outbox.StateSending)
	}

	var pending int
	if err := db.NewRaw("SELECT COUNT(*) FROM mail_outbox WHERE state = ?", string(outbox.StatePending)).Scan(ctx, &pending); err != nil {
		t.Fatalf("count pending: %v", err)
	}
	if pending != 2 {
		t.Errorf("pending jobs = %d, want 2 (the untouched queue job and the stale one)", pending)
	}
}

func TestReclaimStaleFailsAnExhaustedJob(t *testing.T) {
	store, db, _ := newStore(t)
	ctx := context.Background()
	id := enqueueAndClaim(t, store)
	for attempt := 1; attempt < outbox.DefaultMaxAttempts; attempt++ {
		if err := store.MarkRetry(ctx, id, attempt, errors.New("temporary"), time.Now().Add(-time.Hour)); err != nil {
			t.Fatalf("MarkRetry() error = %v", err)
		}
		claimed, err := store.Claim(ctx, 1)
		if err != nil || len(claimed) != 1 {
			t.Fatalf("Claim() = %d jobs, %v; want the retried job", len(claimed), err)
		}
	}
	ageClaim(t, db, id, time.Now().Add(-time.Hour))

	if _, err := store.ReclaimStale(ctx, time.Now().UTC().Add(-time.Minute)); err != nil {
		t.Fatalf("ReclaimStale() error = %v", err)
	}
	job, err := store.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if job.State != outbox.StateFailed {
		t.Fatalf("state = %q, want %q after the last attempt was interrupted", job.State, outbox.StateFailed)
	}
}

func TestMarkSentCompletesAClaimedJob(t *testing.T) {
	store, _, _ := newStore(t)
	ctx := context.Background()
	id := enqueueAndClaim(t, store)

	if err := store.MarkSent(ctx, id, 1); err != nil {
		t.Fatalf("MarkSent() error = %v", err)
	}
	job, err := store.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if job.State != outbox.StateSent {
		t.Fatalf("state = %q, want %q", job.State, outbox.StateSent)
	}

	if err := store.MarkSent(ctx, id, 1); !errors.Is(err, outbox.ErrInvalidTransition) {
		t.Errorf("second MarkSent() error = %v, want outbox.ErrInvalidTransition", err)
	}
	if err := store.MarkSent(ctx, outbox.JobID("missing"), 1); !errors.Is(err, outbox.ErrNotFound) {
		t.Errorf("MarkSent(missing) error = %v, want outbox.ErrNotFound", err)
	}
}

func TestMarkFailedRecordsTheCause(t *testing.T) {
	store, _, _ := newStore(t)
	ctx := context.Background()
	id := enqueueAndClaim(t, store)

	cause := errors.New("recipient rejected")
	if err := store.MarkFailed(ctx, id, 1, cause); err != nil {
		t.Fatalf("MarkFailed() error = %v", err)
	}
	job, err := store.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if job.State != outbox.StateFailed {
		t.Fatalf("state = %q, want %q", job.State, outbox.StateFailed)
	}
	if job.LastError != cause.Error() {
		t.Fatalf("last error = %q, want %q", job.LastError, cause.Error())
	}
}

func TestMarkRetryReschedulesTheJob(t *testing.T) {
	store, _, _ := newStore(t)
	ctx := context.Background()
	id := enqueueAndClaim(t, store)

	// A retry scheduled in the future is not due yet.
	if err := store.MarkRetry(ctx, id, 1, mail.ErrUnavailable, time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("MarkRetry() error = %v", err)
	}
	if jobs, err := store.Claim(ctx, 10); err != nil || len(jobs) != 0 {
		t.Fatalf("Claim() = %d jobs, %v; want none while the retry is not due", len(jobs), err)
	}

	// The rescheduled job is pending again with its cause recorded.
	job, err := store.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if job.State != outbox.StatePending || job.LastError != mail.ErrUnavailable.Error() {
		t.Fatalf("job = %q with %q, want pending with the cause", job.State, job.LastError)
	}
	if err := store.MarkRetry(ctx, id, 1, nil, time.Now().Add(-time.Second)); !errors.Is(err, outbox.ErrInvalidTransition) {
		t.Fatalf("MarkRetry() on a pending job error = %v, want outbox.ErrInvalidTransition", err)
	}

	// A job retried with a due time is claimed again with another attempt.
	dueID := enqueueAndClaim(t, store)
	if err := store.MarkRetry(ctx, dueID, 1, nil, time.Now().Add(-time.Second)); err != nil {
		t.Fatalf("MarkRetry() error = %v", err)
	}
	claimed, err := store.Claim(ctx, 1)
	if err != nil {
		t.Fatalf("Claim() error = %v", err)
	}
	if len(claimed) != 1 || claimed[0].ID != dueID || claimed[0].Attempts != 2 {
		t.Fatalf("claimed = %+v, want job %s with 2 attempts", claimed, dueID)
	}
}

func TestMarkRetryFailsAnExhaustedJob(t *testing.T) {
	store, _, _ := newStore(t)
	ctx := context.Background()
	id := enqueueAndClaim(t, store)

	for attempt := 1; attempt <= outbox.DefaultMaxAttempts; attempt++ {
		if err := store.MarkRetry(ctx, id, attempt, mail.ErrUnavailable, time.Now()); err != nil {
			t.Fatalf("MarkRetry() attempt %d error = %v", attempt, err)
		}
		claimed, err := store.Claim(ctx, 1)
		if err != nil {
			t.Fatalf("Claim() attempt %d error = %v", attempt, err)
		}
		if attempt == outbox.DefaultMaxAttempts {
			if len(claimed) != 0 {
				t.Fatalf("Claim() after exhaustion returned %d jobs, want none", len(claimed))
			}
			break
		}
		if len(claimed) != 1 {
			t.Fatalf("Claim() attempt %d returned %d jobs, want 1", attempt, len(claimed))
		}
	}

	job, err := store.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if job.State != outbox.StateFailed {
		t.Fatalf("state = %q, want %q after exhaustion", job.State, outbox.StateFailed)
	}
	if job.Attempts != outbox.DefaultMaxAttempts {
		t.Fatalf("attempts = %d, want %d", job.Attempts, outbox.DefaultMaxAttempts)
	}
}

func TestTransitionsRequireAClaimedJob(t *testing.T) {
	store, _, _ := newStore(t)
	ctx := context.Background()
	id, err := store.Enqueue(ctx, outbox.Request{Message: testMessage("pending")})
	if err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}

	operations := map[string]func() error{
		"MarkSent":   func() error { return store.MarkSent(ctx, id, 1) },
		"MarkFailed": func() error { return store.MarkFailed(ctx, id, 1, errors.New("x")) },
		"MarkRetry":  func() error { return store.MarkRetry(ctx, id, 1, errors.New("x"), time.Now()) },
	}
	for name, operation := range operations {
		if err := operation(); !errors.Is(err, outbox.ErrInvalidTransition) {
			t.Errorf("%s() on a pending job error = %v, want outbox.ErrInvalidTransition", name, err)
		}
	}
}

func TestPurgeRemovesOnlyOldTerminalJobs(t *testing.T) {
	store, db, _ := newStore(t)
	ctx := context.Background()

	sentID := enqueueAndClaim(t, store)
	if err := store.MarkSent(ctx, sentID, 1); err != nil {
		t.Fatalf("MarkSent() error = %v", err)
	}
	failedID := enqueueAndClaim(t, store)
	if err := store.MarkFailed(ctx, failedID, 1, errors.New("x")); err != nil {
		t.Fatalf("MarkFailed() error = %v", err)
	}
	pendingID, err := store.Enqueue(ctx, outbox.Request{Message: testMessage("pending")})
	if err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}

	if removed, err := store.Purge(ctx, time.Now().Add(-time.Hour)); err != nil || removed != 0 {
		t.Fatalf("Purge(past) = %d, %v; want 0 and nil", removed, err)
	}
	removed, err := store.Purge(ctx, time.Now().Add(time.Second))
	if err != nil {
		t.Fatalf("Purge() error = %v", err)
	}
	if removed != 2 {
		t.Fatalf("Purge() removed %d jobs, want 2", removed)
	}
	if _, err := store.Get(ctx, sentID); !errors.Is(err, outbox.ErrNotFound) {
		t.Errorf("Get(sent) error = %v, want outbox.ErrNotFound", err)
	}
	if _, err := store.Get(ctx, pendingID); err != nil {
		t.Errorf("Get(pending) error = %v, want the job to survive", err)
	}
	if got := count(t, db, "mail_outbox"); got != 1 {
		t.Fatalf("stored %d jobs after purge, want 1", got)
	}
}

func enqueueAndClaim(t *testing.T, store *sqlite.Store) outbox.JobID {
	t.Helper()
	ctx := context.Background()
	id, err := store.Enqueue(ctx, outbox.Request{Message: testMessage("claim me")})
	if err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	claimed, err := store.Claim(ctx, 1)
	if err != nil {
		t.Fatalf("Claim() error = %v", err)
	}
	if len(claimed) != 1 || claimed[0].ID != id {
		t.Fatalf("Claim() = %+v, want job %s", claimed, id)
	}
	return id
}
