// Package logger implements the mail.Transport contract on top of the process
// logger. It is the development delivery: every valid message is logged instead
// of sent, so a local environment needs no mail server and keeps the reset link
// visible in the API output.
package logger

import (
	"context"
	"fmt"

	"github.com/rs/zerolog"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
)

// Transport logs each message it is asked to send. It holds no state and the
// zerolog logger is safe for concurrent use, so the transport is too.
type Transport struct {
	logger *zerolog.Logger
}

// New returns a mail transport that logs messages through l.
func New(l *zerolog.Logger) *Transport {
	return &Transport{logger: l}
}

// Send validates msg and logs it instead of contacting a provider. A cancelled
// or expired context returns an error matching ctx.Err().
func (t *Transport) Send(ctx context.Context, msg mail.Message) (mail.Result, error) {
	if err := mail.ValidateMessage(msg); err != nil {
		return mail.Result{}, err
	}
	if err := ctx.Err(); err != nil {
		return mail.Result{}, fmt.Errorf("mail/logger: send: %w", err)
	}

	recipients := make([]string, 0, len(msg.To)+len(msg.Cc)+len(msg.Bcc))
	for _, address := range [3][]mail.Address{msg.To, msg.Cc, msg.Bcc} {
		for _, a := range address {
			recipients = append(recipients, a.Email)
		}
	}

	t.logger.Info().
		Strs("recipients", recipients).
		Str("subject", msg.Subject).
		Str("text", msg.Text).
		Msg("mail: message logged instead of sent")
	return mail.Result{}, nil
}
