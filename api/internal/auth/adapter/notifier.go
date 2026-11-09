package adapter

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
)

// PasswordResetNotifierConfig configures password reset email delivery.
type PasswordResetNotifierConfig struct {
	// From is the sender, either bare or as "Name <address>".
	From string
	// WebURL is the public URL of the web app, used to build the reset link.
	WebURL string
	// Transport delivers the message and is required: the composition root
	// injects SMTP or the logger adapter.
	Transport mail.Transport
}

// PasswordResetNotifier builds the password reset message and hands it to the
// provider-neutral transport. Message composition stays in the auth slice: the
// transport and the SMTP client never know what a reset email is.
//
// It delivers on the request instead of deferring: a reset token expires after
// PASSWORD_RESET_TTL, so a deferred link could arrive already dead, and the
// forgot-password request logs an immediate failure instead of hiding it
// behind a worker.
type PasswordResetNotifier struct {
	transport mail.Transport
	from      mail.Address
	webURL    string
}

// NewPasswordResetNotifier returns the password reset notifier.
func NewPasswordResetNotifier(cfg PasswordResetNotifierConfig) (*PasswordResetNotifier, error) {
	if cfg.Transport == nil {
		return nil, fmt.Errorf("password reset notifier: transport is required")
	}
	from, err := mail.ParseAddress(cfg.From)
	if err != nil {
		return nil, fmt.Errorf("password reset notifier: %w", err)
	}
	return &PasswordResetNotifier{
		transport: cfg.Transport,
		from:      from,
		webURL:    strings.TrimRight(cfg.WebURL, "/"),
	}, nil
}

// SendPasswordReset emails the reset link to to by handing it to the injected
// transport.
func (n *PasswordResetNotifier) SendPasswordReset(ctx context.Context, to, name, token string, expiresAt time.Time) error {
	name = mail.SafeName(name)
	subject, body := passwordResetEmail(n.webURL, name, token, expiresAt)
	message := mail.Message{
		From:    n.from,
		To:      []mail.Address{{Name: name, Email: to}},
		Subject: subject,
		Text:    body,
	}
	if _, err := n.transport.Send(ctx, message); err != nil {
		return fmt.Errorf("send password reset email: %w", err)
	}
	return nil
}

func passwordResetURL(webURL, token string) string {
	return strings.TrimRight(webURL, "/") + "/reset-password?token=" + url.QueryEscape(token)
}

func passwordResetEmail(webURL, name, token string, expiresAt time.Time) (subject, body string) {
	greeting := "Hi"
	if name != "" {
		greeting = "Hi " + name
	}
	subject = "Reset your Sports password"
	body = fmt.Sprintf(`%s,

We received a request to reset the password of your Sports account.
Open the link below to choose a new password:

%s

The link expires at %s. If you did not request it, ignore this email:
your password stays unchanged.
`, greeting, passwordResetURL(webURL, token), expiresAt.UTC().Format(time.RFC3339))
	return subject, body
}
