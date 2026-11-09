// Package smtp implements the mail.Transport contract on top of an SMTP
// server. It is the only package that imports the SMTP client, so features and
// adapters never do.
//
// A Transport holds no connection: every Send opens, authenticates, delivers and
// closes its own session, which makes it safe for concurrent use.
package smtp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	netmail "net/mail"
	"net/textproto"
	"time"

	gomail "github.com/wneessen/go-mail"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
)

// DefaultTimeout bounds one SMTP exchange when Config.Timeout is zero.
const DefaultTimeout = 10 * time.Second

// Config configures an SMTP transport.
type Config struct {
	// Host is the SMTP server; it is required.
	Host string
	// Port is the SMTP port.
	Port int
	// Username enables SMTP AUTH when non-empty.
	Username string
	Password string
	// TLS requires STARTTLS. Disable it only for a local mail catcher.
	TLS bool
	// Timeout bounds one exchange; zero uses DefaultTimeout.
	Timeout time.Duration
}

// Transport is the SMTP implementation of mail.Transport.
type Transport struct {
	client *gomail.Client
}

// New returns a transport for cfg. It validates the configuration instead of
// falling back to a default, so a typo fails startup.
func New(cfg Config) (*Transport, error) {
	if cfg.Host == "" {
		return nil, fmt.Errorf("mail/smtp: host is required")
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return nil, fmt.Errorf("mail/smtp: port %d is outside 1-65535", cfg.Port)
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	options := []gomail.Option{
		gomail.WithPort(cfg.Port),
		gomail.WithTimeout(timeout),
	}
	if cfg.Username != "" {
		options = append(options,
			gomail.WithSMTPAuth(gomail.SMTPAuthPlain),
			gomail.WithUsername(cfg.Username),
			gomail.WithPassword(cfg.Password),
		)
	}
	if cfg.TLS {
		options = append(options, gomail.WithTLSPolicy(gomail.TLSMandatory))
	} else {
		options = append(options, gomail.WithTLSPolicy(gomail.NoTLS))
	}

	client, err := gomail.NewClient(cfg.Host, options...)
	if err != nil {
		return nil, fmt.Errorf("mail/smtp: create client: %w", err)
	}
	return &Transport{client: client}, nil
}

// Send validates msg and delivers it through the configured server. The
// context stops the attempt before it starts and while dialing; once the SMTP
// exchange begins, Config.Timeout bounds it. A cancelled or expired context
// returns an error matching ctx.Err().
func (t *Transport) Send(ctx context.Context, msg mail.Message) (mail.Result, error) {
	if err := mail.ValidateMessage(msg); err != nil {
		return mail.Result{}, err
	}
	if err := ctx.Err(); err != nil {
		return mail.Result{}, fmt.Errorf("mail/smtp: send: %w", err)
	}

	message, err := buildMessage(msg)
	if err != nil {
		return mail.Result{}, fmt.Errorf("%w: %w", mail.ErrInvalidMessage, err)
	}

	if err := t.client.DialAndSendWithContext(ctx, message); err != nil {
		// A cancelled or expired context is the caller's condition, not a
		// provider failure, so it must not be classified as retryable.
		if ctxErr := ctx.Err(); ctxErr != nil {
			return mail.Result{}, fmt.Errorf("mail/smtp: send: %w", ctxErr)
		}
		return mail.Result{}, mapSendError(err)
	}
	// SMTP has no provider-assigned message id to report.
	return mail.Result{}, nil
}

// buildMessage translates the provider-neutral message into the client's
// message. Validation already rejected every address the client refuses, so the
// only possible failure is reading an attachment.
func buildMessage(msg mail.Message) (*gomail.Msg, error) {
	message := gomail.NewMsg()
	message.FromMailAddress(toNetAddress(msg.From))
	for _, address := range msg.To {
		message.AddToMailAddress(toNetAddress(address))
	}
	for _, address := range msg.Cc {
		message.AddCcMailAddress(toNetAddress(address))
	}
	for _, address := range msg.Bcc {
		message.AddBccMailAddress(toNetAddress(address))
	}
	message.Subject(msg.Subject)

	if msg.Text != "" {
		message.SetBodyString(gomail.TypeTextPlain, msg.Text)
	}
	if msg.HTML != "" {
		if msg.Text == "" {
			message.SetBodyString(gomail.TypeTextHTML, msg.HTML)
		} else {
			message.AddAlternativeString(gomail.TypeTextHTML, msg.HTML)
		}
	}

	for _, attachment := range msg.Attachments {
		var options []gomail.FileOption
		if attachment.ContentType != "" {
			options = append(options, gomail.WithFileContentType(gomail.ContentType(attachment.ContentType)))
		}
		if err := message.AttachReader(attachment.Filename, bytes.NewReader(attachment.Data), options...); err != nil {
			return nil, fmt.Errorf("attachment %q: %w", attachment.Filename, err)
		}
	}
	return message, nil
}

func toNetAddress(address mail.Address) *netmail.Address {
	return &netmail.Address{Name: address.Name, Address: address.Email}
}

// mapSendError classifies a provider failure: temporary SMTP failures and
// network errors may be retried, permanent SMTP refusals may not.
func mapSendError(err error) error {
	var sendErr *gomail.SendError
	if errors.As(err, &sendErr) {
		if sendErr.IsTemp() {
			return fmt.Errorf("%w: %w", mail.ErrUnavailable, err)
		}
		return fmt.Errorf("%w: %w", mail.ErrRejected, err)
	}
	var protoErr *textproto.Error
	if errors.As(err, &protoErr) {
		if protoErr.Code >= 400 && protoErr.Code < 500 {
			return fmt.Errorf("%w: %w", mail.ErrUnavailable, err)
		}
		return fmt.Errorf("%w: %w", mail.ErrRejected, err)
	}
	return fmt.Errorf("%w: %w", mail.ErrUnavailable, err)
}
