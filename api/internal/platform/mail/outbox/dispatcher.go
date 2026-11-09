package outbox

import (
	"context"
	"fmt"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
)

// Dispatcher sends a mail message immediately or defers it durably. It is the
// call site's whole view of delivery: neither path exposes SMTP, SQL or a
// worker.
type Dispatcher interface {
	// SendNow invokes the transport and returns its acceptance or error. A nil
	// error means the provider accepted the message, never that it reached an
	// inbox.
	SendNow(ctx context.Context, msg mail.Message) (mail.Result, error)
	// Enqueue persists the message and returns its identifier only after the
	// write succeeded.
	Enqueue(ctx context.Context, req Request) (JobID, error)
}

// Service is the hybrid dispatcher over one transport and one enqueuer.
type Service struct {
	transport mail.Transport
	enqueuer  Enqueuer
}

// New returns the hybrid dispatcher. Both dependencies are required: a missing
// transport or enqueuer is a wiring bug, so construction fails instead of
// panicking on the first request.
func New(transport mail.Transport, enqueuer Enqueuer) (*Service, error) {
	if transport == nil {
		return nil, fmt.Errorf("mail outbox: transport is required")
	}
	if enqueuer == nil {
		return nil, fmt.Errorf("mail outbox: enqueuer is required")
	}
	return &Service{transport: transport, enqueuer: enqueuer}, nil
}

// SendNow hands msg to the transport and returns its result or error.
func (s *Service) SendNow(ctx context.Context, msg mail.Message) (mail.Result, error) {
	return s.transport.Send(ctx, msg)
}

// Enqueue validates req and persists it, returning its identifier only after
// the store accepted it.
func (s *Service) Enqueue(ctx context.Context, req Request) (JobID, error) {
	if err := ValidateRequest(req); err != nil {
		return "", err
	}
	return s.enqueuer.Enqueue(ctx, req)
}
