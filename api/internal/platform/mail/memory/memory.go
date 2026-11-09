// Package memory provides an in-memory mail.Transport for tests.
//
// A Transport records every message it is asked to send instead of contacting a
// provider, so tests assert on what a caller built without a network or an SMTP
// server. It is safe for concurrent use.
package memory

import (
	"context"
	"sync"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
)

// Transport is an in-memory mail.Transport for tests.
type Transport struct {
	mu   sync.Mutex
	sent []mail.Message
	err  error
}

// New returns an empty in-memory transport.
func New() *Transport {
	return &Transport{}
}

// FailWith makes every later Send return err without recording the message. A
// nil err restores recording.
func (t *Transport) FailWith(err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.err = err
}

// Send validates msg and records it, returning an empty result. The fake
// mirrors the contract: validation fires only when a caller builds an invalid
// message, which is what tests must catch.
func (t *Transport) Send(ctx context.Context, msg mail.Message) (mail.Result, error) {
	if err := mail.ValidateMessage(msg); err != nil {
		return mail.Result{}, err
	}
	if err := ctx.Err(); err != nil {
		return mail.Result{}, err
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	if t.err != nil {
		return mail.Result{}, t.err
	}
	t.sent = append(t.sent, msg)
	return mail.Result{}, nil
}

// Messages returns a copy of the recorded messages in send order.
func (t *Transport) Messages() []mail.Message {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]mail.Message(nil), t.sent...)
}
