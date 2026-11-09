package adapter

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
)

// MailerConfig configures password reset email delivery.
type MailerConfig struct {
	// From is the sender, either bare or as "Name <address>".
	From string
	// WebURL is the public URL of the web app, used to build the reset link.
	WebURL string
	// Transport delivers the message. A nil transport logs the link instead of
	// sending it, so local development needs no mail server.
	Transport mail.Transport
}

// Mailer builds password reset emails and sends them through the
// provider-neutral transport. It never imports an SMTP client: delivery,
// configuration and provider errors stay behind mail.Transport.
type Mailer struct {
	transport mail.Transport
	from      mail.Address
	webURL    string
	logf      func(format string, args ...any)
}

// NewMailer returns the password reset mailer.
func NewMailer(cfg MailerConfig) (*Mailer, error) {
	from, err := mail.ParseAddress(cfg.From)
	if err != nil {
		return nil, fmt.Errorf("password reset mailer: %w", err)
	}
	return &Mailer{
		transport: cfg.Transport,
		from:      from,
		webURL:    strings.TrimRight(cfg.WebURL, "/"),
		logf: func(format string, args ...any) {
			log.Warn().Msgf(format, args...)
		},
	}, nil
}

// SendPasswordReset emails the reset link to to. Without a transport it logs the
// link instead; that development mode is the only place the token is written to
// the logs.
func (m *Mailer) SendPasswordReset(ctx context.Context, to, name, token string, expiresAt time.Time) error {
	name = headerSafeName(name)
	subject, body := passwordResetEmail(m.webURL, name, token, expiresAt)
	if m.transport == nil {
		m.logf("api: SMTP is not configured; password reset email for %s: %s",
			to, passwordResetURL(m.webURL, token))
		return nil
	}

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

// headerSafeName returns name unless it contains a control character, in which
// case it returns "". A display name is user input and must not break out of the
// header; the transport rejects such a message, and dropping the name keeps the
// reset email deliverable instead of silently failing.
func headerSafeName(name string) string {
	for _, r := range name {
		if (r < 0x20 && r != '\t') || r == 0x7f {
			return ""
		}
	}
	return name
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
