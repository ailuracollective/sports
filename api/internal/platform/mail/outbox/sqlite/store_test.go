package sqlite_test

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/platform/database"
	"github.com/ailuracollective/sports/api/internal/platform/mail"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox/migrations"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox/sqlite"
)

func testMessage(subject string) mail.Message {
	return mail.Message{
		From:    mail.Address{Name: "Sports", Email: "no-reply@example.com"},
		To:      []mail.Address{{Name: "Ada", Email: "ada@example.com"}},
		Subject: subject,
		Text:    "Body of " + subject,
		Attachments: []mail.Attachment{
			{Filename: "token.txt", ContentType: "text/plain", Data: []byte("tok")},
		},
	}
}

func openDB(t *testing.T, dsn string) *bun.DB {
	t.Helper()
	db, err := database.Open(dsn, 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(context.Background(), db, migrations.Migrations()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func newStore(t *testing.T) (*sqlite.Store, *bun.DB, string) {
	t.Helper()
	dsn := "file:" + filepath.Join(t.TempDir(), "outbox.db") + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	db := openDB(t, dsn)
	return sqlite.New(db), db, dsn
}

func count(t *testing.T, db *bun.DB, table string) int {
	t.Helper()
	var n int
	if err := db.NewRaw("SELECT COUNT(*) FROM "+table).Scan(context.Background(), &n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func TestEnqueueStoresAPendingJob(t *testing.T) {
	store, _, _ := newStore(t)
	ctx := context.Background()

	id, err := store.Enqueue(ctx, outbox.Request{Message: testMessage("welcome"), Key: " welcome:ada "})
	if err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	if id == "" {
		t.Fatal("Enqueue() id is empty, want a durable identifier")
	}

	job, err := store.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if job.State != outbox.StatePending {
		t.Errorf("state = %q, want %q", job.State, outbox.StatePending)
	}
	if job.Attempts != 0 || job.MaxAttempts != outbox.DefaultMaxAttempts {
		t.Errorf("attempts = %d/%d, want 0/%d", job.Attempts, job.MaxAttempts, outbox.DefaultMaxAttempts)
	}
	if job.Key != "welcome:ada" {
		t.Errorf("key = %q, want the normalized key", job.Key)
	}
	if job.Message.Subject != "welcome" {
		t.Errorf("subject = %q, want %q", job.Message.Subject, "welcome")
	}
	if got := string(job.Message.Attachments[0].Data); got != "tok" {
		t.Errorf("attachment data = %q, want %q", got, "tok")
	}
	if !job.NextAttemptAt.Equal(job.CreatedAt) {
		t.Errorf("next attempt = %s, want the enqueue time %s", job.NextAttemptAt, job.CreatedAt)
	}
}

func TestEnqueueRejectsAnInvalidMessage(t *testing.T) {
	store, db, _ := newStore(t)

	id, err := store.Enqueue(context.Background(), outbox.Request{Message: mail.Message{}})
	if !errors.Is(err, outbox.ErrInvalidRequest) {
		t.Fatalf("Enqueue() error = %v, want outbox.ErrInvalidRequest", err)
	}
	if id != "" {
		t.Fatalf("Enqueue() id = %q, want empty for a rejected message", id)
	}
	if got := count(t, db, "mail_outbox"); got != 0 {
		t.Fatalf("stored %d jobs, want none", got)
	}
}

func TestEnqueueIsIdempotentForKey(t *testing.T) {
	store, db, _ := newStore(t)
	ctx := context.Background()

	first, err := store.Enqueue(ctx, outbox.Request{Message: testMessage("first"), Key: "reset:ada"})
	if err != nil {
		t.Fatalf("first Enqueue() error = %v", err)
	}
	second, err := store.Enqueue(ctx, outbox.Request{Message: testMessage("second"), Key: "reset:ada"})
	if err != nil {
		t.Fatalf("second Enqueue() error = %v", err)
	}
	if first != second {
		t.Fatalf("ids = %q and %q, want the original identifier", first, second)
	}
	if got := count(t, db, "mail_outbox"); got != 1 {
		t.Fatalf("stored %d jobs, want 1", got)
	}

	// An empty key never deduplicates.
	plain, err := store.Enqueue(ctx, outbox.Request{Message: testMessage("a")})
	if err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	other, err := store.Enqueue(ctx, outbox.Request{Message: testMessage("b")})
	if err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	if plain == other {
		t.Fatalf("empty-key ids = %q and %q, want distinct", plain, other)
	}
}

func TestConcurrentEnqueueWithTheSameKeyStoresOneJob(t *testing.T) {
	store, db, _ := newStore(t)

	const workers = 8
	ids := make([]outbox.JobID, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			id, err := store.Enqueue(context.Background(), outbox.Request{Message: testMessage("retry"), Key: "reset:ada"})
			if err != nil {
				t.Errorf("Enqueue() error = %v", err)
				return
			}
			ids[i] = id
		}(i)
	}
	wg.Wait()

	if got := count(t, db, "mail_outbox"); got != 1 {
		t.Fatalf("stored %d jobs, want 1", got)
	}
	for i, id := range ids {
		if id != ids[0] {
			t.Fatalf("worker %d id = %q, want %q", i, id, ids[0])
		}
	}
}

func TestJobsSurviveARestart(t *testing.T) {
	dsn := "file:" + filepath.Join(t.TempDir(), "outbox.db") + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	firstDB := openDB(t, dsn)
	store := sqlite.New(firstDB)

	id, err := store.Enqueue(context.Background(), outbox.Request{Message: testMessage("restart")})
	if err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	if err := firstDB.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	// A new process (a new pool) reads the job that an earlier one wrote.
	secondDB := openDB(t, dsn)
	job, err := sqlite.New(secondDB).Get(context.Background(), id)
	if err != nil {
		t.Fatalf("Get() after restart error = %v", err)
	}
	if job.Message.Subject != "restart" {
		t.Fatalf("subject = %q, want %q", job.Message.Subject, "restart")
	}
	if job.State != outbox.StatePending {
		t.Fatalf("state = %q, want %q", job.State, outbox.StatePending)
	}
}

func TestEnqueueInTxCommitsWithTheBusinessWrite(t *testing.T) {
	store, db, _ := newStore(t)
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `CREATE TABLE business_writes (id INTEGER PRIMARY KEY AUTOINCREMENT)`); err != nil {
		t.Fatalf("create business table: %v", err)
	}

	err := db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO business_writes DEFAULT VALUES`); err != nil {
			return err
		}
		_, err := store.EnqueueInTx(ctx, tx, outbox.Request{Message: testMessage("committed")})
		return err
	})
	if err != nil {
		t.Fatalf("RunInTx() error = %v", err)
	}
	if got := count(t, db, "business_writes"); got != 1 {
		t.Errorf("business rows = %d, want 1", got)
	}
	if got := count(t, db, "mail_outbox"); got != 1 {
		t.Errorf("outbox rows = %d, want 1", got)
	}
}

func TestEnqueueInTxRollsBackWithTheBusinessWrite(t *testing.T) {
	store, db, _ := newStore(t)
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `CREATE TABLE business_writes (id INTEGER PRIMARY KEY AUTOINCREMENT)`); err != nil {
		t.Fatalf("create business table: %v", err)
	}

	rollback := errors.New("business rule failed")
	err := db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO business_writes DEFAULT VALUES`); err != nil {
			return err
		}
		if _, err := store.EnqueueInTx(ctx, tx, outbox.Request{Message: testMessage("rolled back")}); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("RunInTx() error = %v, want %v", err, rollback)
	}
	if got := count(t, db, "business_writes"); got != 0 {
		t.Errorf("business rows = %d, want 0", got)
	}
	if got := count(t, db, "mail_outbox"); got != 0 {
		t.Errorf("outbox rows = %d, want 0", got)
	}
}

func TestEnqueueInTxRejectsAnUnknownHandle(t *testing.T) {
	store, _, _ := newStore(t)

	_, err := store.EnqueueInTx(context.Background(), "not a transaction", outbox.Request{Message: testMessage("x")})
	if !errors.Is(err, outbox.ErrInvalidTransaction) {
		t.Fatalf("EnqueueInTx() error = %v, want outbox.ErrInvalidTransaction", err)
	}
}

func TestClaimTakesEachDueJobOnce(t *testing.T) {
	store, _, _ := newStore(t)
	ctx := context.Background()
	for _, subject := range []string{"one", "two", "three"} {
		if _, err := store.Enqueue(ctx, outbox.Request{Message: testMessage(subject)}); err != nil {
			t.Fatalf("Enqueue() error = %v", err)
		}
	}

	claimed, err := store.Claim(ctx, 2)
	if err != nil {
		t.Fatalf("Claim() error = %v", err)
	}
	if len(claimed) != 2 {
		t.Fatalf("Claim() returned %d jobs, want 2", len(claimed))
	}
	for _, job := range claimed {
		if job.State != outbox.StateSending || job.Attempts != 1 {
			t.Errorf("claimed job %s is %q with %d attempts, want sending with 1", job.ID, job.State, job.Attempts)
		}
	}

	rest, err := store.Claim(ctx, 2)
	if err != nil {
		t.Fatalf("Claim() error = %v", err)
	}
	if len(rest) != 1 {
		t.Fatalf("second Claim() returned %d jobs, want 1", len(rest))
	}
	if again, err := store.Claim(ctx, 2); err != nil || len(again) != 0 {
		t.Fatalf("third Claim() = %d jobs, %v; want none and nil", len(again), err)
	}
}

func TestClaimRejectsAnInvalidLimit(t *testing.T) {
	store, _, _ := newStore(t)
	for _, limit := range []int{0, -1, outbox.MaxClaimBatch + 1} {
		if _, err := store.Claim(context.Background(), limit); !errors.Is(err, outbox.ErrInvalidLimit) {
			t.Errorf("Claim(%d) error = %v, want outbox.ErrInvalidLimit", limit, err)
		}
	}
}

func TestConcurrentClaimsDoNotDuplicateJobs(t *testing.T) {
	store, _, _ := newStore(t)
	ctx := context.Background()
	const jobs = 30
	for i := 0; i < jobs; i++ {
		if _, err := store.Enqueue(ctx, outbox.Request{Message: testMessage("job")}); err != nil {
			t.Fatalf("Enqueue() error = %v", err)
		}
	}

	var mu sync.Mutex
	seen := make(map[outbox.JobID]int, jobs)
	var wg sync.WaitGroup
	for worker := 0; worker < 6; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				claimed, err := store.Claim(ctx, 4)
				if err != nil {
					t.Errorf("Claim() error = %v", err)
					return
				}
				if len(claimed) == 0 {
					return
				}
				mu.Lock()
				for _, job := range claimed {
					seen[job.ID]++
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if len(seen) != jobs {
		t.Fatalf("claimed %d distinct jobs, want %d", len(seen), jobs)
	}
	for id, times := range seen {
		if times != 1 {
			t.Errorf("job %s claimed %d times, want once", id, times)
		}
	}
}

// ageClaim rewrites a claim's lease timestamp into the past, as if the
// process that claimed it had died.
func ageClaim(t *testing.T, db *bun.DB, id outbox.JobID, at time.Time) {
	t.Helper()
	_, err := db.NewRaw("UPDATE mail_outbox SET updated_at = ? WHERE id = ?",
		at.UTC().Format("2006-01-02 15:04:05.999999-07:00"), string(id)).Exec(context.Background())
	if err != nil {
		t.Fatalf("age claim: %v", err)
	}
}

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
		if err := store.MarkRetry(ctx, id, errors.New("temporary"), time.Now().Add(-time.Hour)); err != nil {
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

	if err := store.MarkSent(ctx, id); err != nil {
		t.Fatalf("MarkSent() error = %v", err)
	}
	job, err := store.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if job.State != outbox.StateSent {
		t.Fatalf("state = %q, want %q", job.State, outbox.StateSent)
	}

	if err := store.MarkSent(ctx, id); !errors.Is(err, outbox.ErrInvalidTransition) {
		t.Errorf("second MarkSent() error = %v, want outbox.ErrInvalidTransition", err)
	}
	if err := store.MarkSent(ctx, outbox.JobID("missing")); !errors.Is(err, outbox.ErrNotFound) {
		t.Errorf("MarkSent(missing) error = %v, want outbox.ErrNotFound", err)
	}
}

func TestMarkFailedRecordsTheCause(t *testing.T) {
	store, _, _ := newStore(t)
	ctx := context.Background()
	id := enqueueAndClaim(t, store)

	cause := errors.New("recipient rejected")
	if err := store.MarkFailed(ctx, id, cause); err != nil {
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
	if err := store.MarkRetry(ctx, id, mail.ErrUnavailable, time.Now().Add(time.Hour)); err != nil {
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
	if err := store.MarkRetry(ctx, id, nil, time.Now().Add(-time.Second)); !errors.Is(err, outbox.ErrInvalidTransition) {
		t.Fatalf("MarkRetry() on a pending job error = %v, want outbox.ErrInvalidTransition", err)
	}

	// A job retried with a due time is claimed again with another attempt.
	dueID := enqueueAndClaim(t, store)
	if err := store.MarkRetry(ctx, dueID, nil, time.Now().Add(-time.Second)); err != nil {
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
		if err := store.MarkRetry(ctx, id, mail.ErrUnavailable, time.Now()); err != nil {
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
		"MarkSent":   func() error { return store.MarkSent(ctx, id) },
		"MarkFailed": func() error { return store.MarkFailed(ctx, id, errors.New("x")) },
		"MarkRetry":  func() error { return store.MarkRetry(ctx, id, errors.New("x"), time.Now()) },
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
	if err := store.MarkSent(ctx, sentID); err != nil {
		t.Fatalf("MarkSent() error = %v", err)
	}
	failedID := enqueueAndClaim(t, store)
	if err := store.MarkFailed(ctx, failedID, errors.New("x")); err != nil {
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
