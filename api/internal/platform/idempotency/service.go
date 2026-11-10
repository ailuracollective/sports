package idempotency

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/rs/zerolog"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
)

// Defaults for a service created without explicit options.
const (
	// DefaultLeaseTTL is how long an in-progress reservation blocks identical
	// requests. It must exceed the slowest protected operation.
	DefaultLeaseTTL = 30 * time.Second
	// DefaultRetentionTTL is how long a completed response stays replayable.
	DefaultRetentionTTL = 24 * time.Hour
	// DefaultMaxRequestBodyBytes bounds the fingerprinted request body.
	DefaultMaxRequestBodyBytes = 1 << 20
	// DefaultMaxResponseBodyBytes bounds the stored response body.
	DefaultMaxResponseBodyBytes = 64 << 10
)

// maxClaimAttempts bounds the retry loop used when a reservation expires
// between Claim and Read. A larger number would spin under a failing store.
const maxClaimAttempts = 3

// maxHeaderValueBytes bounds a retained header value.
const maxHeaderValueBytes = 2048

// Decision is the outcome of one Execute call.
type Decision uint8

const (
	// DecisionExecuted means the operation ran in this call. Retained reports
	// whether its response was stored for replay.
	DecisionExecuted Decision = iota + 1
	// DecisionReplayed means a completed response was returned and the
	// operation did not run.
	DecisionReplayed
	// DecisionConflict means an identical request still holds the reservation.
	DecisionConflict
	// DecisionMismatch means the key was reused with different request
	// content; the stored response was not replayed.
	DecisionMismatch
)

// String returns the stable label used in logs.
func (d Decision) String() string {
	switch d {
	case DecisionExecuted:
		return "executed"
	case DecisionReplayed:
		return "replayed"
	case DecisionConflict:
		return "conflict"
	case DecisionMismatch:
		return "mismatch"
	default:
		return "unknown"
	}
}

// Response is the HTTP outcome of a protected operation.
type Response struct {
	// Status is the response status, between 100 and 599.
	Status int
	// Headers carries the response headers. Only the replayable allowlist is
	// retained; every other header is dropped before storage.
	Headers map[string]string
	// Body is the response body.
	Body []byte
}

// Result reports what Execute decided. Response is set only for
// DecisionReplayed, and Retained only describes DecisionExecuted.
type Result struct {
	Decision Decision
	Response Response
	Retained bool
}

// Operation runs the protected work exactly once per reservation.
type Operation func(ctx context.Context) (Response, error)

// Options configures a Service. Zero values select the defaults.
type Options struct {
	LeaseTTL             time.Duration
	RetentionTTL         time.Duration
	MaxRequestBodyBytes  int
	MaxResponseBodyBytes int
	// Logger receives decision and failure events. Nil disables logging; the
	// service never logs keys, fingerprints, actors, bodies or headers.
	Logger *zerolog.Logger
}

// Service classifies and orchestrates idempotent requests on top of a
// provider-neutral reservation store. It is safe for concurrent use.
type Service struct {
	reservations         cache.IdempotencyStore
	lifecycle            *Lifecycle
	leaseTTL             time.Duration
	retentionTTL         time.Duration
	maxRequestBodyBytes  int
	maxResponseBodyBytes int
	logger               zerolog.Logger
}

// NewService validates the dependencies and options. The lifecycle must be
// built from a statemachine service with Definition() registered, so a
// misconfigured composition root fails at startup instead of during a request.
func NewService(reservations cache.IdempotencyStore, lifecycle *Lifecycle, options Options) (*Service, error) {
	if reservations == nil {
		return nil, errors.New("idempotency: reservations store is required")
	}
	if lifecycle == nil {
		return nil, errors.New("idempotency: lifecycle is required")
	}

	leaseTTL, err := resolveTTL("lease", options.LeaseTTL, DefaultLeaseTTL)
	if err != nil {
		return nil, err
	}
	retentionTTL, err := resolveTTL("retention", options.RetentionTTL, DefaultRetentionTTL)
	if err != nil {
		return nil, err
	}
	maxRequestBodyBytes, err := resolveLimit("max request body bytes", options.MaxRequestBodyBytes, DefaultMaxRequestBodyBytes)
	if err != nil {
		return nil, err
	}
	maxResponseBodyBytes, err := resolveLimit("max response body bytes", options.MaxResponseBodyBytes, DefaultMaxResponseBodyBytes)
	if err != nil {
		return nil, err
	}

	logger := zerolog.Nop()
	if options.Logger != nil {
		logger = *options.Logger
	}

	return &Service{
		reservations:         reservations,
		lifecycle:            lifecycle,
		leaseTTL:             leaseTTL,
		retentionTTL:         retentionTTL,
		maxRequestBodyBytes:  maxRequestBodyBytes,
		maxResponseBodyBytes: maxResponseBodyBytes,
		logger:               logger,
	}, nil
}

// MaxRequestBodyBytes returns the configured limit for the fingerprinted request
// body. The HTTP layer uses it to read and restore the body without guessing the
// service's configuration.
func (s *Service) MaxRequestBodyBytes() int { return s.maxRequestBodyBytes }

// MaxResponseBodyBytes returns the configured limit for a retained response
// body. The HTTP layer uses it to bound its capture buffer: a larger body is
// kept one byte above the limit so the service releases it as unretainable
// instead of storing a truncated response.
func (s *Service) MaxResponseBodyBytes() int { return s.maxResponseBodyBytes }

// resolveTTL applies the cache TTL rules and rejects persistent reservations.
func resolveTTL(name string, ttl, fallback time.Duration) (time.Duration, error) {
	resolved, err := cache.ResolveTTL(ttl, fallback)
	if err != nil {
		return 0, fmt.Errorf("idempotency: %s ttl: %w", name, err)
	}
	if resolved <= 0 {
		return 0, fmt.Errorf("idempotency: %s ttl: %w: persistent reservations are not supported", name, cache.ErrInvalidTTL)
	}
	return resolved, nil
}

func resolveLimit(name string, value, fallback int) (int, error) {
	if value == 0 {
		return fallback, nil
	}
	if value < 0 {
		return 0, fmt.Errorf("idempotency: %s must be positive", name)
	}
	return value, nil
}

// Execute runs operation at most once per scoped key and classifies the
// request. It never runs operation without a successful reservation, and every
// storage failure before the operation is returned as ErrStorage.
func (s *Service) Execute(ctx context.Context, request Request, operation Operation) (Result, error) {
	if operation == nil {
		return Result{}, fmt.Errorf("%w: operation is required", ErrInvalidRequest)
	}
	if err := request.validate(s.maxRequestBodyBytes); err != nil {
		return Result{}, err
	}

	fingerprint := request.fingerprint()
	key := request.storageKey()

	for attempt := 1; attempt <= maxClaimAttempts; attempt++ {
		owner, err := newOwner()
		if err != nil {
			return Result{}, fmt.Errorf("%w: owner token: %w", ErrStorage, err)
		}

		claimed, err := s.reservations.Claim(ctx, key, owner, fingerprint, s.leaseTTL)
		if err != nil {
			return Result{}, storageError("claim", err)
		}
		if claimed {
			return s.runWithLease(ctx, request, operation, key, owner)
		}

		result, retry, err := s.inspect(ctx, request, key, fingerprint)
		if err != nil {
			return Result{}, err
		}
		if !retry {
			return result, nil
		}
	}

	return Result{}, fmt.Errorf("%w: reservation disappeared before it could be read: %w", ErrStorage, cache.ErrMiss)
}

// runWithLease renews an owned reservation while protected work is running.
// The heartbeat stops before completion so it cannot extend a completed record.
func (s *Service) runWithLease(ctx context.Context, request Request, operation Operation, key, owner string) (Result, error) {
	interval := s.leaseTTL / 3
	if interval < time.Millisecond {
		interval = time.Millisecond
	}
	stop := make(chan struct{})
	done := make(chan struct{})
	var once sync.Once
	go func() {
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				renewCtx, cancel := context.WithTimeout(context.Background(), interval)
				renewed, err := s.reservations.Renew(renewCtx, key, owner, s.leaseTTL)
				cancel()
				if err != nil {
					s.logger.Warn().Err(err).Msg("idempotency: lease renewal failed")
				} else if !renewed {
					s.logger.Warn().Msg("idempotency: lease ownership lost")
					return
				}
			}
		}
	}()
	defer func() {
		once.Do(func() { close(stop) })
		<-done
	}()
	return s.run(ctx, request, operation, key, owner)
}

// run executes the operation under an owned reservation and stores the
// response when the retention policy allows it. Once the operation has
// succeeded, no failure returns an error: failing the request would invite the
// client to retry a side effect that already happened, so any such failure only
// degrades replay. Errors remain on the operation itself, where a retry is
// safe.
func (s *Service) run(ctx context.Context, request Request, operation Operation, key, owner string) (Result, error) {
	defer func() {
		// A panicking operation must release its reservation: otherwise the key
		// stays in processing state until the lease expires and every retry
		// during that window answers DecisionConflict without re-running the
		// operation.
		if recovered := recover(); recovered != nil {
			s.release(ctx, key, owner)
			panic(recovered)
		}
	}()

	response, err := operation(ctx)
	if err != nil {
		s.release(ctx, key, owner)
		return Result{}, err
	}

	if err := validateStatus(response.Status); err != nil {
		s.notRetained(ctx, request, key, owner, err)
		return Result{Decision: DecisionExecuted}, nil
	}

	// An unsuccessful response carries no retained bytes: it is released
	// regardless of its size, so a retry can run the operation again.
	if !retainable(response.Status) {
		s.release(ctx, key, owner)
		s.logDecision(request, DecisionExecuted)
		return Result{Decision: DecisionExecuted}, nil
	}

	record, err := s.record(response)
	if err != nil {
		s.notRetained(ctx, request, key, owner, err)
		return Result{Decision: DecisionExecuted}, nil
	}

	if err := s.canComplete(); err != nil {
		s.notRetained(ctx, request, key, owner, err)
		return Result{Decision: DecisionExecuted}, nil
	}

	saved, err := s.reservations.Complete(ctx, key, owner, record, s.retentionTTL)
	switch {
	case err != nil:
		// The business operation already succeeded. Failing the request now
		// would make the client retry and execute it again, so the replay
		// guarantee degrades instead.
		s.logger.Error().Err(err).Msg("idempotency: response not retained")
	case !saved:
		s.logger.Warn().Msg("idempotency: reservation lost before completion")
	}

	s.logDecision(request, DecisionExecuted)
	return Result{Decision: DecisionExecuted, Retained: saved && err == nil}, nil
}

// canComplete applies the lifecycle pre-check: completion is allowed from a
// processing reservation. Any other answer is a configuration bug; it degrades
// replay like every other failure after a successful operation.
func (s *Service) canComplete() error {
	allowed, err := s.lifecycle.CanComplete(cache.IdempotencyProcessing)
	if err != nil {
		return fmt.Errorf("idempotency: lifecycle: %w", err)
	}
	if !allowed {
		return fmt.Errorf("idempotency: lifecycle: completion is not allowed from %q", cache.IdempotencyProcessing)
	}
	return nil
}

// notRetained releases a reservation after a successful operation whose
// response cannot be retained. The failure is logged, never returned: the
// caller already owes the client the operation's outcome.
func (s *Service) notRetained(ctx context.Context, request Request, key, owner string, cause error) {
	s.release(ctx, key, owner)
	s.logger.Error().Err(cause).Msg("idempotency: response not retained")
	s.logDecision(request, DecisionExecuted)
}

// inspect classifies an unclaimed request. retry reports that the reservation
// expired between Claim and Read, so Execute may claim again.
func (s *Service) inspect(ctx context.Context, request Request, key, fingerprint string) (Result, bool, error) {
	record, err := s.reservations.Read(ctx, key)
	if errors.Is(err, cache.ErrMiss) {
		return Result{}, true, nil
	}
	if err != nil {
		return Result{}, false, storageError("read", err)
	}

	// A reused key must never replay a response recorded for another request,
	// whatever state the record is in.
	if record.Fingerprint != fingerprint {
		s.logDecision(request, DecisionMismatch)
		return Result{Decision: DecisionMismatch}, false, nil
	}

	switch record.State {
	case cache.IdempotencyCompleted:
		response, err := s.replayResponse(record)
		if err != nil {
			return Result{}, false, err
		}
		s.logDecision(request, DecisionReplayed)
		return Result{Decision: DecisionReplayed, Response: response}, false, nil
	case cache.IdempotencyProcessing:
		s.logDecision(request, DecisionConflict)
		return Result{Decision: DecisionConflict}, false, nil
	default:
		return Result{}, false, fmt.Errorf("%w: stored state %q", ErrStorage, record.State)
	}
}

// record validates the response and selects the retainable data. Headers
// outside the allowlist are dropped rather than rejected: middleware captures
// every header, and only replay-safe ones belong in storage.
func (s *Service) record(response Response) (cache.IdempotencyRecord, error) {
	if err := validateStatus(response.Status); err != nil {
		return cache.IdempotencyRecord{}, err
	}
	if len(response.Body) > s.maxResponseBodyBytes {
		return cache.IdempotencyRecord{}, fmt.Errorf(
			"%w: body is %d bytes, above the %d byte limit",
			ErrInvalidResponse, len(response.Body), s.maxResponseBodyBytes,
		)
	}

	var headers map[string]string
	for name, value := range response.Headers {
		canonical := http.CanonicalHeaderKey(name)
		if _, ok := replayableHeaders[canonical]; !ok {
			continue
		}
		if len(value) > maxHeaderValueBytes {
			return cache.IdempotencyRecord{}, fmt.Errorf(
				"%w: header %s is longer than %d bytes",
				ErrInvalidResponse, canonical, maxHeaderValueBytes,
			)
		}
		if !safeHeaderValue(value) {
			return cache.IdempotencyRecord{}, fmt.Errorf("%w: header %s contains a control character", ErrInvalidResponse, canonical)
		}
		if headers == nil {
			headers = make(map[string]string, len(replayableHeaders))
		}
		headers[canonical] = value
	}

	return cache.IdempotencyRecord{Status: response.Status, Headers: headers, Body: response.Body}, nil
}

// replayResponse validates the stored record and returns an independent copy,
// so a caller cannot mutate data another goroutine may replay.
func (s *Service) replayResponse(record cache.IdempotencyRecord) (Response, error) {
	stored, err := s.record(Response{Status: record.Status, Headers: record.Headers, Body: record.Body})
	if err != nil {
		return Response{}, fmt.Errorf("%w: stored response: %w", ErrStorage, err)
	}

	var headers map[string]string
	if len(stored.Headers) > 0 {
		headers = make(map[string]string, len(stored.Headers))
		for name, value := range stored.Headers {
			headers[name] = value
		}
	}

	return Response{
		Status:  stored.Status,
		Headers: headers,
		Body:    append([]byte(nil), stored.Body...),
	}, nil
}

// release removes an owned processing reservation. A failure is logged and
// ignored: the operation outcome is more important, and the lease expires.
func (s *Service) release(ctx context.Context, key, owner string) {
	if _, err := s.reservations.Release(ctx, key, owner); err != nil {
		s.logger.Warn().Err(err).Msg("idempotency: release failed")
	}
}

// logDecision records the classification without any request data beyond the
// endpoint scope.
func (s *Service) logDecision(request Request, decision Decision) {
	s.logger.Debug().
		Str("decision", decision.String()).
		Str("scope", request.Scope).
		Msg("idempotency: decision")
}

// retainable reports whether a response status is stored for replay. Errors and
// redirects are released: they are either transient or cheap to recompute.
func retainable(status int) bool {
	return status >= 200 && status < 300
}

func validateStatus(status int) error {
	if status < 100 || status > 599 {
		return fmt.Errorf("%w: status %d is outside 100-599", ErrInvalidResponse, status)
	}
	return nil
}

// replayableHeaders is the allowlist of response headers a replay repeats.
// Cookies, credentials, caching directives and hop-by-hop headers are
// deliberately absent.
var replayableHeaders = map[string]struct{}{
	"Content-Type":     {},
	"Content-Language": {},
	"Location":         {},
	"Link":             {},
}

func safeHeaderValue(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] < 0x20 || value[i] == 0x7f {
			return false
		}
	}
	return true
}

// newOwner returns an unpredictable per-attempt token. It is never sent to
// clients and never logged.
func newOwner() (string, error) {
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(token[:]), nil
}

// storageError keeps ErrStorage and the underlying cache error in one chain.
func storageError(operation string, err error) error {
	return fmt.Errorf("%w: %s: %w", ErrStorage, operation, err)
}
