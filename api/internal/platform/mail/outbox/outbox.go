// Package outbox defines the durable mail outbox contract and the hybrid
// dispatcher that lets callers send immediately or defer delivery.
//
// A mail.Transport performs one send attempt; a Store persists a deferred
// message. Both stay behind contracts, so callers never import SMTP, SQL or a
// background worker. Enqueueing is durable only: this package never uses a
// goroutine, the cache or process memory as a queue.
package outbox

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
)

// Limits keep a job and a claim batch bounded.
const (
	// DefaultMaxAttempts is how many send attempts a job gets before it is
	// considered failed.
	DefaultMaxAttempts = 5
	// MaxDedupeKeyLength bounds the caller-supplied idempotency key in bytes.
	MaxDedupeKeyLength = 128
	// MaxClaimBatch bounds how many jobs one Claim may take.
	MaxClaimBatch = 100
	// DefaultRetention is how long terminal jobs are kept before Purge may
	// remove them.
	DefaultRetention = 30 * 24 * time.Hour
)

// State is one step of a deferred message's lifecycle.
type State string

// Lifecycle states. A job starts pending; a claim moves it to sending; a send
// ends in sent or failed. MarkRetry returns it to pending for another attempt.
const (
	StatePending State = "pending"
	StateSending State = "sending"
	StateSent    State = "sent"
	StateFailed  State = "failed"
)

// JobID identifies a persisted deferred message.
type JobID string

var (
	// ErrInvalidRequest reports a request the contract rejects before anything
	// is stored. It is a programming error, not an outage.
	ErrInvalidRequest = errors.New("mail outbox: invalid request")
	// ErrNotFound reports a job identifier the store does not know.
	ErrNotFound = errors.New("mail outbox: job not found")
	// ErrInvalidTransition reports a lifecycle operation that does not apply to
	// the job's current state, for example completing a queued job.
	ErrInvalidTransition = errors.New("mail outbox: invalid transition")
	// ErrInvalidTransaction reports a transaction handle the store cannot join.
	ErrInvalidTransaction = errors.New("mail outbox: invalid transaction handle")
	// ErrInvalidLimit reports a claim batch outside 1..MaxClaimBatch.
	ErrInvalidLimit = errors.New("mail outbox: invalid claim limit")
)

// Request is one deferred message.
type Request struct {
	// Message is delivered later exactly as built here.
	Message mail.Message
	// Key is an optional caller-supplied deduplication key. Enqueueing the same
	// key again returns the original job identifier instead of storing a second
	// job, so a retried enqueue is safe. An empty key never deduplicates.
	Key string
}

// Job is one stored deferred message.
type Job struct {
	ID            JobID
	Key           string
	State         State
	Message       mail.Message
	Attempts      int
	MaxAttempts   int
	LastError     string
	NextAttemptAt time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Enqueuer persists deferred messages. It is the only capability the
// dispatcher needs; the processor that later delivers jobs uses Store.
type Enqueuer interface {
	// Enqueue validates req and stores it atomically. It returns the durable
	// job identifier only after the write succeeded; a rejected or failed
	// request stores nothing and returns no identifier.
	Enqueue(ctx context.Context, req Request) (JobID, error)
	// EnqueueInTx stores req inside the caller's transaction, so the enqueue
	// and the business write commit or roll back together. tx is the storage
	// handle the business write used (Bun: bun.Tx); the contract keeps it
	// opaque. An unrecognized handle returns ErrInvalidTransaction.
	EnqueueInTx(ctx context.Context, tx any, req Request) (JobID, error)
}

// Store is the durable outbox: enqueueing plus the lifecycle a background
// processor drives. Implementations must be safe for concurrent use by
// multiple goroutines and must be atomic at the operation level.
//
// Implementations validate every request with ValidateRequest and store
// nothing when it fails. They never log message content.
type Store interface {
	Enqueuer

	// Get returns the job with the given identifier or ErrNotFound.
	Get(ctx context.Context, id JobID) (Job, error)
	// Claim atomically moves up to limit due, pending jobs that still have
	// attempts left into the sending state, increments their attempts and
	// returns them. Concurrent claims never receive the same job.
	Claim(ctx context.Context, limit int) ([]Job, error)
	// ReclaimStale returns interrupted claims to the queue. A job claimed by a
	// process that died stays in sending; this moves sending jobs last updated
	// before the cutoff back to pending so another worker can retry them, and
	// turns one whose attempts are exhausted into failed instead. It reports
	// how many jobs changed. The cutoff is the lease deadline, so it must be
	// older than any in-flight send.
	ReclaimStale(ctx context.Context, before time.Time) (int64, error)
	// MarkSent marks a claimed job delivered only for its active attempt.
	MarkSent(ctx context.Context, id JobID, attempt int) error
	// MarkRetry returns the active claim to pending for another attempt at next,
	// recording cause. A job that exhausted MaxAttempts becomes failed instead.
	MarkRetry(ctx context.Context, id JobID, attempt int, cause error, next time.Time) error
	// MarkFailed ends the active claim permanently, recording cause.
	MarkFailed(ctx context.Context, id JobID, attempt int, cause error) error
	// Purge removes sent and failed jobs last updated before the cutoff and
	// reports how many were removed. Pending and sending jobs are never
	// removed, so a deliverable message is never lost to retention.
	Purge(ctx context.Context, before time.Time) (int64, error)
}

// ValidateRequest reports the first rule req violates as an error wrapping
// ErrInvalidRequest. It is deterministic, so callers may treat the error as a
// programming error.
func ValidateRequest(req Request) error {
	if err := mail.ValidateMessage(req.Message); err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidRequest, err)
	}
	// Validate the stored form: the store normalizes the key, so a padded key
	// whose trimmed form fits was never too long.
	key := NormalizeKey(req.Key)
	if len(key) > MaxDedupeKeyLength {
		return fmt.Errorf("%w: key is longer than %d bytes", ErrInvalidRequest, MaxDedupeKeyLength)
	}
	if hasControl(key) {
		return fmt.Errorf("%w: key contains a control character", ErrInvalidRequest)
	}
	return nil
}

// hasControl reports bytes that would break out of a log line or an index key.
func hasControl(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

// NormalizeKey trims the key so equivalent requests deduplicate together. An
// all-space key means no deduplication.
func NormalizeKey(key string) string {
	return strings.TrimSpace(key)
}
