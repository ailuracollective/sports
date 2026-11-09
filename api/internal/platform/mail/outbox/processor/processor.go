// Package processor delivers the jobs of the durable mail outbox.
//
// A delivery is at least once: the job is claimed before the transport is
// invoked and marked sent only after it accepted the message. If the process
// dies between the acceptance and MarkSent, the lease recovery requeues the job
// and the message can be delivered twice; the README documents that risk and
// the handler that invokes the worker. The worker never logs message content:
// only the job identifier, the attempt and the outcome are observable.
package processor

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/rs/zerolog"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox"
)

// Defaults bound one worker invocation. The lease covers a whole claimed
// batch, from the claim until the last job of the batch finishes, so it must
// outlast one batch's processing time; otherwise a concurrent worker could
// recover jobs that are still being sent.
const (
	DefaultLease       = 5 * time.Minute
	DefaultBatch       = 20
	DefaultBackoffBase = 30 * time.Second
	DefaultBackoffMax  = time.Hour
	// MinTokenLength is the shortest accepted MAIL_WORKER_TOKEN. A shorter
	// shared secret is not worth the protection it pretends to give.
	MinTokenLength = 32
)

// Report summarizes one worker invocation. The counts are the observable
// outcome of a scheduler call; no message content is included.
type Report struct {
	Reclaimed int `json:"reclaimed"`
	Claimed   int `json:"claimed"`
	Sent      int `json:"sent"`
	Retried   int `json:"retried"`
	Failed    int `json:"failed"`
	Errored   int `json:"errored"`
}

// Options configure a Processor. A zero value takes the package defaults, so a
// caller only sets what it needs; Now, Rand and Logger are injectable for
// deterministic tests.
type Options struct {
	// Lease is how long a claimed batch may stay in sending before another
	// worker may recover it, so it must outlast one batch's processing time.
	Lease time.Duration
	// Batch bounds how many jobs one invocation claims.
	Batch int
	// BackoffBase and BackoffMax bound the exponential retry delay.
	BackoffBase time.Duration
	BackoffMax  time.Duration
	// Jitter randomizes the delay by +/- Jitter (0..1). Zero disables it.
	Jitter float64
	Now    func() time.Time
	Rand   func() float64
	Logger *zerolog.Logger
}

// Processor sends due outbox jobs through one transport.
type Processor struct {
	store      outbox.Store
	transport  mail.Transport
	lease      time.Duration
	batch      int
	backoffMin time.Duration
	backoffMax time.Duration
	jitter     float64
	now        func() time.Time
	random     func() float64
	logger     zerolog.Logger
}

// New validates the dependencies and options. A missing store or transport is
// a wiring bug, so it fails at startup instead of on the first invocation.
func New(store outbox.Store, transport mail.Transport, opts Options) (*Processor, error) {
	if store == nil {
		return nil, fmt.Errorf("mail worker: store is required")
	}
	if transport == nil {
		return nil, fmt.Errorf("mail worker: transport is required")
	}

	if opts.Lease < 0 {
		return nil, fmt.Errorf("mail worker: lease must be positive, got %s", opts.Lease)
	}
	if opts.Lease == 0 {
		opts.Lease = DefaultLease
	}
	if opts.Batch < 0 || opts.Batch > outbox.MaxClaimBatch {
		return nil, fmt.Errorf("mail worker: batch must be between 1 and %d, got %d", outbox.MaxClaimBatch, opts.Batch)
	}
	if opts.Batch == 0 {
		opts.Batch = DefaultBatch
	}
	if opts.BackoffBase < 0 {
		return nil, fmt.Errorf("mail worker: backoff base must be positive, got %s", opts.BackoffBase)
	}
	if opts.BackoffBase == 0 {
		opts.BackoffBase = DefaultBackoffBase
	}
	if opts.BackoffMax < 0 {
		return nil, fmt.Errorf("mail worker: backoff max must be positive, got %s", opts.BackoffMax)
	}
	if opts.BackoffMax == 0 {
		opts.BackoffMax = DefaultBackoffMax
	}
	if opts.BackoffMax < opts.BackoffBase {
		return nil, fmt.Errorf("mail worker: backoff max %s is shorter than the base %s", opts.BackoffMax, opts.BackoffBase)
	}
	if opts.Jitter < 0 || opts.Jitter >= 1 {
		return nil, fmt.Errorf("mail worker: jitter must be in [0, 1), got %v", opts.Jitter)
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Rand == nil {
		opts.Rand = rand.Float64
	}
	logger := zerolog.Nop()
	if opts.Logger != nil {
		logger = *opts.Logger
	}

	return &Processor{
		store:      store,
		transport:  transport,
		lease:      opts.Lease,
		batch:      opts.Batch,
		backoffMin: opts.BackoffBase,
		backoffMax: opts.BackoffMax,
		jitter:     opts.Jitter,
		now:        opts.Now,
		random:     opts.Rand,
		logger:     logger,
	}, nil
}

// Run reclaims expired leases, claims one due batch and delivers it. A store
// failure stops the invocation with an error; a per-job delivery failure is a
// job outcome, not a run failure, so one bad message never blocks the queue.
func (p *Processor) Run(ctx context.Context) (Report, error) {
	var report Report

	reclaimed, err := p.store.ReclaimStale(ctx, p.now().Add(-p.lease))
	if err != nil {
		return report, fmt.Errorf("mail worker: reclaim stale jobs: %w", err)
	}
	report.Reclaimed = int(reclaimed)

	jobs, err := p.store.Claim(ctx, p.batch)
	if err != nil {
		return report, fmt.Errorf("mail worker: claim jobs: %w", err)
	}
	report.Claimed = len(jobs)

	for _, job := range jobs {
		if ctx.Err() != nil {
			// The claim already consumed an attempt; stop here and let the
			// lease recover the remaining jobs instead of failing them.
			p.logger.Warn().Str("job_id", string(job.ID)).Msg("mail worker: interrupted; the lease will recover the job")
			break
		}
		p.deliver(ctx, job, &report)
	}

	p.logger.Info().
		Int("reclaimed", report.Reclaimed).
		Int("claimed", report.Claimed).
		Int("sent", report.Sent).
		Int("retried", report.Retried).
		Int("failed", report.Failed).
		Int("errored", report.Errored).
		Msg("mail worker: run finished")
	return report, nil
}

// deliver performs one send attempt and records its outcome. Context
// cancellation is not an outcome: the job stays claimed and the lease recovers
// it, because the provider may or may not have accepted the message.
func (p *Processor) deliver(ctx context.Context, job outbox.Job, report *Report) {
	_, sendErr := p.transport.Send(ctx, job.Message)
	if ctx.Err() != nil {
		p.logger.Warn().
			Str("job_id", string(job.ID)).
			Int("attempt", job.Attempts).
			Msg("mail worker: interrupted; the lease will recover the job")
		return
	}

	switch {
	case sendErr == nil:
		if err := p.store.MarkSent(ctx, job.ID); err != nil {
			p.fail(job, "sent", err, report)
			return
		}
		report.Sent++
		p.logger.Info().
			Str("job_id", string(job.ID)).
			Int("attempt", job.Attempts).
			Str("outcome", "sent").
			Msg("mail worker: job delivered")

	case permanent(sendErr):
		if err := p.store.MarkFailed(ctx, job.ID, sendErr); err != nil {
			p.fail(job, "failed", err, report)
			return
		}
		report.Failed++
		p.logger.Warn().
			Str("job_id", string(job.ID)).
			Int("attempt", job.Attempts).
			Str("outcome", "failed_permanent").
			Msg("mail worker: job failed permanently")

	default:
		next := p.now().Add(p.nextDelay(job.Attempts))
		if err := p.store.MarkRetry(ctx, job.ID, sendErr, next); err != nil {
			p.fail(job, "retry", err, report)
			return
		}
		if job.Attempts >= job.MaxAttempts {
			report.Failed++
			p.logger.Warn().
				Str("job_id", string(job.ID)).
				Int("attempt", job.Attempts).
				Str("outcome", "failed_exhausted").
				Msg("mail worker: job exhausted its attempts")
			return
		}
		report.Retried++
		p.logger.Warn().
			Str("job_id", string(job.ID)).
			Int("attempt", job.Attempts).
			Str("outcome", "retry").
			Time("next_attempt_at", next).
			Msg("mail worker: job scheduled for retry")
	}
}

// fail records a store failure for one job. The cause is the store operation,
// never the message content.
func (p *Processor) fail(job outbox.Job, operation string, err error, report *Report) {
	report.Errored++
	p.logger.Error().
		Str("job_id", string(job.ID)).
		Int("attempt", job.Attempts).
		Str("operation", operation).
		Err(err).
		Msg("mail worker: could not record the job outcome")
}

// permanent reports whether err is a provider refusal that retrying cannot
// fix. An invalid message is a programming bug and an unknown error is treated
// as transient, so the attempt budget still bounds it.
func permanent(err error) bool {
	return errors.Is(err, mail.ErrRejected) || errors.Is(err, mail.ErrInvalidMessage)
}

// nextDelay returns the jittered exponential backoff after a failed attempt.
func (p *Processor) nextDelay(attempts int) time.Duration {
	if attempts < 1 {
		attempts = 1
	}
	delay := p.backoffMin
	for i := 1; i < attempts && delay < p.backoffMax; i++ {
		delay *= 2
	}
	if delay > p.backoffMax {
		delay = p.backoffMax
	}
	if p.jitter == 0 {
		return delay
	}
	// factor is in [1-jitter, 1+jitter): negative jitter never happens, and
	// jitter < 1 keeps the delay positive.
	return time.Duration(float64(delay) * (1 - p.jitter + 2*p.jitter*p.random()))
}
