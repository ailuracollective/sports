// Package sqlite persists deferred mail in the API's Bun/SQLite database.
//
// The adapter is the only package that knows the outbox schema and SQL. It
// stores the rendered message as JSON, keeps the lifecycle in the state column
// and enforces every transition with a compare-and-set so concurrent instances
// cannot claim the same job.
package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/platform/database"
	"github.com/ailuracollective/sports/api/internal/platform/mail"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox"
)

// maxErrorLength bounds the recorded failure cause so one provider error
// cannot grow a row without limit.
const maxErrorLength = 1024

// jobRow is the Bun representation of one outbox entry.
type jobRow struct {
	bun.BaseModel `bun:"table:mail_outbox,alias:o"`

	ID            string    `bun:",pk,type:text"`
	DedupeKey     *string   `bun:"dedupe_key,type:text"`
	State         string    `bun:",notnull,type:text"`
	Message       []byte    `bun:",notnull,type:blob"`
	Attempts      int       `bun:",notnull,default:0"`
	MaxAttempts   int       `bun:",notnull"`
	LastError     string    `bun:",notnull,type:text"`
	NextAttemptAt time.Time `bun:",notnull,type:timestamp"`
	CreatedAt     time.Time `bun:",notnull,type:timestamp"`
	UpdatedAt     time.Time `bun:",notnull,type:timestamp"`
}

// Store is the SQLite outbox.
type Store struct {
	db  bun.IDB
	now func() time.Time
}

// New returns a Store over db. The database is shared: the composition root
// owns the pool and opens it once per process.
func New(db *bun.DB) *Store {
	return &Store{db: db, now: time.Now}
}

// Enqueue validates req and stores it in its own transaction.
func (s *Store) Enqueue(ctx context.Context, req outbox.Request) (outbox.JobID, error) {
	return s.enqueue(ctx, s.db, req)
}

// EnqueueInTx stores req inside tx, the caller's Bun transaction. Any other
// handle is rejected with outbox.ErrInvalidTransaction.
func (s *Store) EnqueueInTx(ctx context.Context, tx any, req outbox.Request) (outbox.JobID, error) {
	transaction, ok := tx.(bun.Tx)
	if !ok {
		return "", fmt.Errorf("%w: %T", outbox.ErrInvalidTransaction, tx)
	}
	return s.enqueue(ctx, transaction, req)
}

func (s *Store) enqueue(ctx context.Context, db bun.IDB, req outbox.Request) (outbox.JobID, error) {
	if err := outbox.ValidateRequest(req); err != nil {
		return "", err
	}

	payload, err := json.Marshal(req.Message)
	if err != nil {
		return "", fmt.Errorf("mail outbox: encode message: %w", err)
	}

	now := s.now().UTC()
	row := jobRow{
		ID:            uuid.NewString(),
		State:         string(outbox.StatePending),
		Message:       payload,
		MaxAttempts:   outbox.DefaultMaxAttempts,
		NextAttemptAt: now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	key := outbox.NormalizeKey(req.Key)
	if key != "" {
		row.DedupeKey = &key
	}

	for {
		insert := db.NewInsert().Model(&row)
		if key != "" {
			insert = insert.On("CONFLICT (dedupe_key) DO NOTHING")
		}
		result, err := insert.Exec(ctx)
		if err != nil {
			return "", fmt.Errorf("mail outbox: enqueue: %w", err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return "", fmt.Errorf("mail outbox: enqueue: %w", err)
		}
		if affected > 0 {
			return outbox.JobID(row.ID), nil
		}

		// The deduplication key already exists: a retried enqueue returns the
		// original identifier instead of storing a second job.
		var existing jobRow
		err = db.NewSelect().Model(&existing).Column("id").Where("o.dedupe_key = ?", key).Scan(ctx)
		if database.IsNotFound(err) {
			// The conflicting row was purged between the insert and the
			// select, so the key is free again; store a new job instead of
			// failing the retried enqueue.
			continue
		}
		if err != nil {
			return "", fmt.Errorf("mail outbox: resolve dedupe key: %w", err)
		}
		return outbox.JobID(existing.ID), nil
	}
}

// Get returns one job or outbox.ErrNotFound.
func (s *Store) Get(ctx context.Context, id outbox.JobID) (outbox.Job, error) {
	var row jobRow
	err := s.db.NewSelect().Model(&row).Where("o.id = ?", string(id)).Scan(ctx)
	if err != nil {
		if database.IsNotFound(err) {
			return outbox.Job{}, fmt.Errorf("%w: %s", outbox.ErrNotFound, id)
		}
		return outbox.Job{}, fmt.Errorf("mail outbox: get job: %w", err)
	}
	return toJob(row)
}

// Claim atomically takes up to limit due pending jobs. The single UPDATE keeps
// concurrent claimers from seeing the same rows: each row is moved to sending
// before it is returned.
func (s *Store) Claim(ctx context.Context, limit int) ([]outbox.Job, error) {
	if limit < 1 || limit > outbox.MaxClaimBatch {
		return nil, fmt.Errorf("%w: %d", outbox.ErrInvalidLimit, limit)
	}

	now := s.now().UTC()
	var rows []jobRow
	err := s.db.NewRaw(`
UPDATE mail_outbox
SET state = ?, attempts = attempts + 1, updated_at = ?
WHERE id IN (
    SELECT id FROM mail_outbox
    WHERE state = ? AND next_attempt_at <= ? AND attempts < max_attempts
    ORDER BY next_attempt_at, created_at
    LIMIT ?
)
RETURNING id, dedupe_key, state, message, attempts, max_attempts, last_error,
          next_attempt_at, created_at, updated_at`,
		string(outbox.StateSending), now,
		string(outbox.StatePending), now,
		limit,
	).Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("mail outbox: claim: %w", err)
	}

	jobs := make([]outbox.Job, 0, len(rows))
	for _, row := range rows {
		job, err := toJob(row)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}
	return jobs, nil
}

// ReclaimStale returns sending jobs whose lease expired to the queue. The
// updated_at written by Claim is the lease heartbeat: a job older than before
// was claimed by a process that did not finish, so another worker may retry it
// as long as attempts remain. A stale job that exhausted its attempts becomes
// failed here instead of silently disappearing from the queue.
func (s *Store) ReclaimStale(ctx context.Context, before time.Time) (int64, error) {
	now := s.now().UTC()
	result, err := s.db.NewUpdate().
		Model((*jobRow)(nil)).
		Set("state = CASE WHEN attempts >= max_attempts THEN ? ELSE ? END", string(outbox.StateFailed), string(outbox.StatePending)).
		Set("next_attempt_at = ?", now).
		Set("last_error = ?", "lease expired").
		Set("updated_at = ?", now).
		Where("o.state = ? AND o.updated_at < ?", string(outbox.StateSending), before.UTC()).
		Exec(ctx)
	if err != nil {
		return 0, fmt.Errorf("mail outbox: reclaim stale: %w", err)
	}
	reclaimed, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("mail outbox: reclaim stale: %w", err)
	}
	return reclaimed, nil
}

// MarkSent records delivery only for the active claim attempt.
func (s *Store) MarkSent(ctx context.Context, id outbox.JobID, attempt int) error {
	result, err := s.db.NewUpdate().
		Model((*jobRow)(nil)).
		Set("state = ?", string(outbox.StateSent)).
		Set("last_error = ''").
		Set("updated_at = ?", s.now().UTC()).
		Where("o.id = ? AND o.state = ? AND o.attempts = ?", string(id), string(outbox.StateSending), attempt).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("mail outbox: mark sent: %w", err)
	}
	return s.transition(ctx, result, id)
}

// MarkRetry schedules another attempt, or fails a job that exhausted its
// attempts in the same statement so it cannot silently stay in sending.
func (s *Store) MarkRetry(ctx context.Context, id outbox.JobID, attempt int, cause error, next time.Time) error {
	result, err := s.db.NewUpdate().
		Model((*jobRow)(nil)).
		Set("state = CASE WHEN attempts >= max_attempts THEN ? ELSE ? END", string(outbox.StateFailed), string(outbox.StatePending)).
		Set("next_attempt_at = ?", next.UTC()).
		Set("last_error = ?", errorText(cause)).
		Set("updated_at = ?", s.now().UTC()).
		Where("o.id = ? AND o.state = ? AND o.attempts = ?", string(id), string(outbox.StateSending), attempt).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("mail outbox: mark retry: %w", err)
	}
	return s.transition(ctx, result, id)
}

// MarkFailed ends only the active claim attempt permanently.
func (s *Store) MarkFailed(ctx context.Context, id outbox.JobID, attempt int, cause error) error {
	result, err := s.db.NewUpdate().
		Model((*jobRow)(nil)).
		Set("state = ?", string(outbox.StateFailed)).
		Set("last_error = ?", errorText(cause)).
		Set("updated_at = ?", s.now().UTC()).
		Where("o.id = ? AND o.state = ? AND o.attempts = ?", string(id), string(outbox.StateSending), attempt).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("mail outbox: mark failed: %w", err)
	}
	return s.transition(ctx, result, id)
}

// Purge removes terminal jobs last updated before the cutoff. Pending and
// sending jobs are never removed.
func (s *Store) Purge(ctx context.Context, before time.Time) (int64, error) {
	result, err := s.db.NewDelete().
		Model((*jobRow)(nil)).
		Where("o.state IN (?)", bun.In([]string{string(outbox.StateSent), string(outbox.StateFailed)})).
		Where("o.updated_at < ?", before.UTC()).
		Exec(ctx)
	if err != nil {
		return 0, fmt.Errorf("mail outbox: purge: %w", err)
	}
	removed, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("mail outbox: purge: %w", err)
	}
	return removed, nil
}

// transition maps a no-op update to the reason: a missing job or a job in an
// unexpected state.
func (s *Store) transition(ctx context.Context, result sql.Result, id outbox.JobID) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("mail outbox: transition: %w", err)
	}
	if affected > 0 {
		return nil
	}

	var state string
	err = s.db.NewRaw("SELECT state FROM mail_outbox WHERE id = ?", string(id)).Scan(ctx, &state)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("%w: %s", outbox.ErrNotFound, id)
	case err != nil:
		return fmt.Errorf("mail outbox: read state: %w", err)
	default:
		return fmt.Errorf("%w: %s is %s", outbox.ErrInvalidTransition, id, state)
	}
}

func toJob(row jobRow) (outbox.Job, error) {
	var msg mail.Message
	if err := json.Unmarshal(row.Message, &msg); err != nil {
		return outbox.Job{}, fmt.Errorf("mail outbox: decode message %s: %w", row.ID, err)
	}
	job := outbox.Job{
		ID:            outbox.JobID(row.ID),
		State:         outbox.State(row.State),
		Message:       msg,
		Attempts:      row.Attempts,
		MaxAttempts:   row.MaxAttempts,
		LastError:     row.LastError,
		NextAttemptAt: row.NextAttemptAt,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
	}
	if row.DedupeKey != nil {
		job.Key = *row.DedupeKey
	}
	return job, nil
}

func errorText(cause error) string {
	if cause == nil {
		return ""
	}
	text := cause.Error()
	if len(text) <= maxErrorLength {
		return text
	}
	// End on a rune boundary so last_error stays valid UTF-8.
	cut := maxErrorLength
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut]
}
