package adapter

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
)

// MailerConfig configures password reset email delivery.
type MailerConfig struct {
	// From is the sender, either bare or as "Name <address>".
	From string
	// WebURL is the public URL of the web app, used to build the reset link.
	WebURL string
	// Transport delivers the message and is required: the composition root
	// injects SMTP or the logger adapter.
	Transport mail.Transport
}

// Mailer builds password reset emails and sends them through the
// provider-neutral transport. It never imports an SMTP client: delivery,
// configuration and provider errors stay behind mail.Transport.
type Mailer struct {
	transport mail.Transport
	from      mail.Address
	webURL    string
}

// NewMailer returns the password reset mailer.
func NewMailer(cfg MailerConfig) (*Mailer, error) {
	if cfg.Transport == nil {
		return nil, fmt.Errorf("password reset mailer: transport is required")
	}
	from, err := mail.ParseAddress(cfg.From)
	if err != nil {
		return nil, fmt.Errorf("password reset mailer: %w", err)
	}
	return &Mailer{
		transport: cfg.Transport,
		from:      from,
		webURL:    strings.TrimRight(cfg.WebURL, "/"),
	}, nil
}

// SendPasswordReset emails the reset link to to by handing it to the injected
// transport. The logger adapter is the development delivery: it logs the
// message, which is the only place the token is written to the logs.
func (m *Mailer) SendPasswordReset(ctx context.Context, to, name, token string, expiresAt time.Time) error {
	name = mail.SafeName(name)
	subject, body := passwordResetEmail(m.webURL, name, token, expiresAt)
	message := mail.Message{
		From:    m.from,
		To:      []mail.Address{{Name: name, Email: to}},
		Subject: subject,
		Text:    body,
	}
	if _, err := m.transport.Send(ctx, message); err != nil {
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
