package adapter

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox"
)

// PasswordResetNotifierConfig configures password reset email delivery.
type PasswordResetNotifierConfig struct {
	// From is the sender, either bare or as "Name <address>".
	From string
	// WebURL is the public URL of the web app, used to build the reset link.
	WebURL string
	// Dispatcher sends the message. The composition root passes the shared
	// hybrid dispatcher; the notifier only uses its immediate path.
	Dispatcher outbox.Dispatcher
}

// PasswordResetNotifier builds the password reset message and hands it to the
// shared mail dispatcher. Message composition stays in the auth slice: the
// dispatcher, the transport and the SMTP client never know what a reset email
// is.
//
// It sends immediately instead of enqueueing: a reset token expires after
// PASSWORD_RESET_TTL, so deferring the message can deliver a link that is
// already dead, and the forgot-password request logs an immediate failure
// instead of hiding it behind a worker.
type PasswordResetNotifier struct {
	dispatcher outbox.Dispatcher
	from       mail.Address
	webURL     string
}

// NewPasswordResetNotifier returns the password reset notifier.
func NewPasswordResetNotifier(cfg PasswordResetNotifierConfig) (*PasswordResetNotifier, error) {
	if cfg.Dispatcher == nil {
		return nil, fmt.Errorf("password reset notifier: dispatcher is required")
	}
	from, err := mail.ParseAddress(cfg.From)
	if err != nil {
		return nil, fmt.Errorf("password reset notifier: %w", err)
	}
	return &PasswordResetNotifier{
		dispatcher: cfg.Dispatcher,
		from:       from,
		webURL:     strings.TrimRight(cfg.WebURL, "/"),
	}, nil
}

// SendPasswordReset emails the reset link to to through the shared dispatcher's
// immediate path.
func (n *PasswordResetNotifier) SendPasswordReset(ctx context.Context, to, name, token string, expiresAt time.Time) error {
	name = mail.SafeName(name)
	subject, body := passwordResetEmail(n.webURL, name, token, expiresAt)
	message := mail.Message{
		From:    n.from,
		To:      []mail.Address{{Name: name, Email: to}},
		Subject: subject,
		Text:    body,
	}
	if _, err := n.dispatcher.SendNow(ctx, message); err != nil {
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
