package processor_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox/processor"
)

var fixedNow = time.Date(2026, 1, 9, 12, 0, 0, 0, time.UTC)

func testMessage() mail.Message {
	return mail.Message{
		From:    mail.Address{Name: "Sports", Email: "no-reply@example.com"},
		To:      []mail.Address{{Name: "Ada", Email: "ada@example.com"}},
		Subject: "reset your password",
		Text:    "secret-token-123",
	}
}

func testJob(id string, attempts, maxAttempts int) outbox.Job {
	return outbox.Job{
		ID:          outbox.JobID(id),
		State:       outbox.StateSending,
		Message:     testMessage(),
		Attempts:    attempts,
		MaxAttempts: maxAttempts,
	}
}

type retryCall struct {
	id    outbox.JobID
	cause error
	next  time.Time
}

type failedCall struct {
	id    outbox.JobID
	cause error
}

type storeStub struct {
	reclaimBefore time.Time
	reclaimed     int64
	reclaimErr    error
	claimJobs     []outbox.Job
	claimErr      error

	sent      []outbox.JobID
	retried   []retryCall
	failed    []failedCall
	markErr   error
	claimedAt []int
}

func (s *storeStub) Enqueue(context.Context, outbox.Request) (outbox.JobID, error) {
	return "", nil
}

func (s *storeStub) EnqueueInTx(_ context.Context, _ any, req outbox.Request) (outbox.JobID, error) {
	return s.Enqueue(context.Background(), req)
}

func (s *storeStub) Get(context.Context, outbox.JobID) (outbox.Job, error) {
	return outbox.Job{}, outbox.ErrNotFound
}

func (s *storeStub) Claim(_ context.Context, limit int) ([]outbox.Job, error) {
	if s.claimErr != nil {
		return nil, s.claimErr
	}
	count := min(len(s.claimJobs), limit)
	jobs := s.claimJobs[:count]
	s.claimJobs = s.claimJobs[count:]
	s.claimedAt = append(s.claimedAt, limit)
	return jobs, nil
}

func (s *storeStub) ReclaimStale(_ context.Context, before time.Time) (int64, error) {
	s.reclaimBefore = before
	return s.reclaimed, s.reclaimErr
}

func (s *storeStub) MarkSent(_ context.Context, id outbox.JobID, _ int) error {
	if s.markErr != nil {
		return s.markErr
	}
	s.sent = append(s.sent, id)
	return nil
}

func (s *storeStub) MarkRetry(_ context.Context, id outbox.JobID, _ int, cause error, next time.Time) error {
	if s.markErr != nil {
		return s.markErr
	}
	s.retried = append(s.retried, retryCall{id: id, cause: cause, next: next})
	return nil
}

func (s *storeStub) MarkFailed(_ context.Context, id outbox.JobID, _ int, cause error) error {
	if s.markErr != nil {
		return s.markErr
	}
	s.failed = append(s.failed, failedCall{id: id, cause: cause})
	return nil
}

func (s *storeStub) Purge(context.Context, time.Time) (int64, error) { return 0, nil }

type transportStub struct {
	errs     []error
	messages []mail.Message
}

func (t *transportStub) Send(_ context.Context, msg mail.Message) (mail.Result, error) {
	t.messages = append(t.messages, msg)
	if len(t.errs) == 0 {
		return mail.Result{}, nil
	}
	err := t.errs[0]
	t.errs = t.errs[1:]
	return mail.Result{}, err
}

func newProcessor(t *testing.T, store outbox.Store, transport mail.Transport, opts processor.Options) *processor.Processor {
	t.Helper()
	if opts.Now == nil {
		opts.Now = func() time.Time { return fixedNow }
	}
	if opts.Rand == nil {
		opts.Rand = func() float64 { return 0.5 }
	}
	p, err := processor.New(store, transport, opts)
	if err != nil {
		t.Fatalf("processor.New() error = %v", err)
	}
	return p
}

func TestRunDeliversAClaimedJob(t *testing.T) {
	store := &storeStub{claimJobs: []outbox.Job{testJob("job-1", 1, 5)}}
	transport := &transportStub{}
	worker := newProcessor(t, store, transport, processor.Options{})

	report, err := worker.Run(context.Background())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if report.Claimed != 1 || report.Sent != 1 {
		t.Fatalf("report = %+v, want one claimed and one sent job", report)
	}
	if len(store.sent) != 1 || store.sent[0] != "job-1" {
		t.Fatalf("MarkSent() called with %v, want job-1", store.sent)
	}
	if len(transport.messages) != 1 {
		t.Fatalf("transport received %d messages, want 1", len(transport.messages))
	}
}

func TestRunReclaimsExpiredLeasesBeforeClaiming(t *testing.T) {
	store := &storeStub{reclaimed: 2}
	worker := newProcessor(t, store, &transportStub{}, processor.Options{Lease: 5 * time.Minute})

	report, err := worker.Run(context.Background())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if report.Reclaimed != 2 {
		t.Errorf("reclaimed = %d, want 2", report.Reclaimed)
	}
	if want := fixedNow.Add(-5 * time.Minute); !store.reclaimBefore.Equal(want) {
		t.Errorf("reclaim cutoff = %s, want %s", store.reclaimBefore, want)
	}
}

func TestRunSchedulesBoundedExponentialBackoff(t *testing.T) {
	cases := []struct {
		attempts int
		want     time.Duration
	}{
		{attempts: 1, want: 30 * time.Second},
		{attempts: 2, want: time.Minute},
		{attempts: 3, want: 2 * time.Minute},
		{attempts: 5, want: 8 * time.Minute},
		{attempts: 20, want: time.Hour},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%d attempts", tc.attempts), func(t *testing.T) {
			store := &storeStub{claimJobs: []outbox.Job{testJob("job-1", tc.attempts, 100)}}
			transport := &transportStub{errs: []error{fmt.Errorf("%w: mailbox busy", mail.ErrUnavailable)}}
			// A fixed 0.5 jitter factor is exactly 1x, so the base delay is
			// observable without hiding the jitter arithmetic.
			worker := newProcessor(t, store, transport, processor.Options{Jitter: 0.2})

			report, err := worker.Run(context.Background())
			if err != nil {
				t.Fatalf("Run() error = %v", err)
			}
			if report.Retried != 1 {
				t.Fatalf("report = %+v, want one retry", report)
			}
			if len(store.retried) != 1 {
				t.Fatalf("MarkRetry() called %d times, want 1", len(store.retried))
			}
			got := store.retried[0].next.Sub(fixedNow)
			if diff := got - tc.want; diff < -time.Millisecond || diff > time.Millisecond {
				t.Errorf("next attempt = %s, want %s", store.retried[0].next, fixedNow.Add(tc.want))
			}
		})
	}
}

func TestRunAppliesJitterToTheDelay(t *testing.T) {
	base := 100 * time.Second
	cases := []struct {
		name  string
		value float64
	}{
		{name: "lowest", value: 0},
		{name: "highest", value: 0.9999},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &storeStub{claimJobs: []outbox.Job{testJob("job-1", 1, 100)}}
			transport := &transportStub{errs: []error{mail.ErrUnavailable}}
			worker := newProcessor(t, store, transport, processor.Options{
				BackoffBase: base,
				Jitter:      0.2,
				Rand:        func() float64 { return tc.value },
			})

			if _, err := worker.Run(context.Background()); err != nil {
				t.Fatalf("Run() error = %v", err)
			}
			want := time.Duration(float64(base) * (1 - 0.2 + 2*0.2*tc.value))
			got := store.retried[0].next.Sub(fixedNow)
			if diff := got - want; diff < -time.Millisecond || diff > time.Millisecond {
				t.Errorf("delay = %s, want %s", got, want)
			}
		})
	}
}

func TestRunFailsARejectedMessagePermanently(t *testing.T) {
	store := &storeStub{claimJobs: []outbox.Job{testJob("job-1", 1, 5)}}
	transport := &transportStub{errs: []error{fmt.Errorf("%w: unknown recipient", mail.ErrRejected)}}
	worker := newProcessor(t, store, transport, processor.Options{})

	report, err := worker.Run(context.Background())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if report.Failed != 1 || report.Retried != 0 {
		t.Fatalf("report = %+v, want one permanent failure and no retry", report)
	}
	if len(store.failed) != 1 || len(store.retried) != 0 {
		t.Fatalf("MarkFailed/MarkRetry = %d/%d, want 1/0", len(store.failed), len(store.retried))
	}
}

func TestRunTreatsAnUnknownErrorAsTransient(t *testing.T) {
	store := &storeStub{claimJobs: []outbox.Job{testJob("job-1", 1, 5)}}
	transport := &transportStub{errs: []error{errors.New("connection reset")}}
	worker := newProcessor(t, store, transport, processor.Options{})

	report, err := worker.Run(context.Background())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if report.Retried != 1 || report.Failed != 0 {
		t.Fatalf("report = %+v, want a retry for an unknown error", report)
	}
}

func TestRunFailsAnExhaustedJob(t *testing.T) {
	store := &storeStub{claimJobs: []outbox.Job{testJob("job-1", 5, 5)}}
	transport := &transportStub{errs: []error{mail.ErrUnavailable}}
	worker := newProcessor(t, store, transport, processor.Options{})

	report, err := worker.Run(context.Background())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if report.Failed != 1 || report.Retried != 0 {
		t.Fatalf("report = %+v, want the last attempt to fail the job", report)
	}
	// The store marks it failed in the same MarkRetry statement; the worker
	// still records the outcome as failed, not retried.
	if len(store.retried) != 1 {
		t.Fatalf("MarkRetry() called %d times, want the exhaustion attempt recorded", len(store.retried))
	}
}

// TestCrashAfterProviderAcceptanceDuplicatesDelivery documents the at-least-once
// guarantee: the transport accepts, MarkSent fails, the job stays sending and
// the next lease recovery delivers the message again.
func TestCrashAfterProviderAcceptanceDuplicatesDelivery(t *testing.T) {
	store := &storeStub{
		claimJobs: []outbox.Job{testJob("job-1", 1, 5)},
		markErr:   errors.New("database unavailable"),
	}
	transport := &transportStub{}
	worker := newProcessor(t, store, transport, processor.Options{})

	report, err := worker.Run(context.Background())
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	// The transport accepted, but the outcome could not be recorded, so the
	// run reports an error rather than a sent job.
	if report.Sent != 0 || report.Errored != 1 {
		t.Fatalf("report = %+v, want the failed mark recorded and no completed job", report)
	}
	if len(transport.messages) != 1 {
		t.Fatalf("transport received %d messages, want the accepted send", len(transport.messages))
	}
	if len(store.sent) != 0 {
		t.Fatalf("MarkSent() recorded %v despite failing", store.sent)
	}

	// The lease expires and the job is delivered again: this is the duplicate
	// the README warns about.
	store.markErr = nil
	store.claimJobs = []outbox.Job{testJob("job-1", 2, 5)}
	if _, err := worker.Run(context.Background()); err != nil {
		t.Fatalf("second Run() error = %v", err)
	}
	if len(transport.messages) != 2 {
		t.Fatalf("transport received %d messages, want the documented duplicate of 2", len(transport.messages))
	}
}

func TestRunDoesNotClaimWhenAlreadyInterrupted(t *testing.T) {
	store := &storeStub{claimJobs: []outbox.Job{testJob("job-1", 1, 5)}}
	transport := &transportStub{}
	worker := newProcessor(t, store, transport, processor.Options{})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	report, err := worker.Run(ctx)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if report.Claimed != 0 || report.Sent != 0 || report.Errored != 0 {
		t.Fatalf("report = %+v, want no claim or delivery after cancellation", report)
	}
	if len(store.claimJobs) != 1 {
		t.Fatalf("unclaimed jobs = %d, want the pending job untouched", len(store.claimJobs))
	}
	if len(transport.messages) != 0 || len(store.sent) != 0 || len(store.retried) != 0 || len(store.failed) != 0 {
		t.Fatal("an interrupted run sent or marked a job")
	}
}

func TestRunNeverLogsMessageContent(t *testing.T) {
	var buf bytes.Buffer
	logger := zerolog.New(&buf)
	store := &storeStub{claimJobs: []outbox.Job{
		testJob("job-1", 1, 5),
		testJob("job-2", 1, 5),
	}}
	transport := &transportStub{errs: []error{
		nil,
		fmt.Errorf("%w: unknown recipient", mail.ErrRejected),
	}}
	worker := newProcessor(t, store, transport, processor.Options{Logger: &logger})

	if _, err := worker.Run(context.Background()); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	logs := buf.String()
	for _, secret := range []string{"ada@example.com", "secret-token-123", "reset your password", "unknown recipient"} {
		if strings.Contains(logs, secret) {
			t.Errorf("logs contain message content %q:\n%s", secret, logs)
		}
	}
	for _, want := range []string{"job-1", "job-2", "run finished"} {
		if !strings.Contains(logs, want) {
			t.Errorf("logs are missing %q:\n%s", want, logs)
		}
	}
}

func TestRunReportsStoreFailures(t *testing.T) {
	store := &storeStub{claimErr: errors.New("database is locked")}
	worker := newProcessor(t, store, &transportStub{}, processor.Options{})

	if _, err := worker.Run(context.Background()); err == nil {
		t.Fatal("Run() error = nil, want the claim failure")
	}
}

func TestNewRejectsInvalidOptions(t *testing.T) {
	store := &storeStub{}
	transport := &transportStub{}
	cases := []struct {
		name string
		opts processor.Options
		want string
	}{
		{name: "negative lease", opts: processor.Options{Lease: -time.Second}, want: "lease"},
		{name: "batch above the limit", opts: processor.Options{Batch: outbox.MaxClaimBatch + 1}, want: "batch"},
		{name: "negative backoff base", opts: processor.Options{BackoffBase: -time.Second}, want: "backoff base"},
		{name: "negative backoff max", opts: processor.Options{BackoffMax: -time.Second}, want: "backoff max"},
		{name: "max shorter than base", opts: processor.Options{BackoffBase: time.Minute, BackoffMax: time.Second}, want: "shorter"},
		{name: "full jitter", opts: processor.Options{Jitter: 1}, want: "jitter"},
		{name: "negative jitter", opts: processor.Options{Jitter: -0.1}, want: "jitter"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := processor.New(store, transport, tc.opts)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("New() error = %v, want it to mention %q", err, tc.want)
			}
		})
	}
	if _, err := processor.New(nil, transport, processor.Options{}); err == nil {
		t.Error("New(nil, transport) error = nil, want the missing store")
	}
	if _, err := processor.New(store, nil, processor.Options{}); err == nil {
		t.Error("New(store, nil) error = nil, want the missing transport")
	}
}
