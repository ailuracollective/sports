package adapter

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/wneessen/go-mail"
)

// MailerConfig configures password reset email delivery.
type MailerConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	// WebURL is the public URL of the web app, used to build the reset link.
	WebURL string
	// TLS requires STARTTLS. Disable it only for a local mail catcher.
	TLS bool
}

// Mailer sends password reset emails over SMTP. Without a host it logs the
// reset link instead, so local development needs no mail server. Deployments
// set SMTP_HOST and friends so tokens are never written to the logs.
type Mailer struct {
	client *mail.Client
	from   string
	webURL string
	logf   func(format string, args ...any)
}

// NewMailer returns the password reset mailer.
func NewMailer(cfg MailerConfig) (*Mailer, error) {
	m := &Mailer{
		from:   cfg.From,
		webURL: strings.TrimRight(cfg.WebURL, "/"),
		logf: func(format string, args ...any) {
			log.Warn().Msgf(format, args...)
		},
	}
	if cfg.Host == "" {
		return m, nil
	}

	options := []mail.Option{
		mail.WithPort(cfg.Port),
		mail.WithTimeout(10 * time.Second),
	}
	if cfg.Username != "" {
		options = append(options,
			mail.WithSMTPAuth(mail.SMTPAuthPlain),
			mail.WithUsername(cfg.Username),
			mail.WithPassword(cfg.Password),
		)
	}
	if cfg.TLS {
		options = append(options, mail.WithTLSPolicy(mail.TLSMandatory))
	} else {
		options = append(options, mail.WithTLSPolicy(mail.NoTLS))
	}

	client, err := mail.NewClient(cfg.Host, options...)
	if err != nil {
		return nil, fmt.Errorf("create mail client: %w", err)
	}
	m.client = client
	return m, nil
}

// SendPasswordReset emails the reset link to to. When SMTP is not configured it
// logs the link instead; that development mode is the only place the token is
// written to the logs.
func (m *Mailer) SendPasswordReset(ctx context.Context, to, name, token string, expiresAt time.Time) error {
	subject, body := passwordResetEmail(m.webURL, name, token, expiresAt)
	if m.client == nil {
		m.logf("api: SMTP is not configured; password reset email for %s: %s",
			to, passwordResetURL(m.webURL, token))
		return nil
	}

	message := mail.NewMsg()
	if err := message.From(m.from); err != nil {
		return fmt.Errorf("build password reset email: %w", err)
	}
	if err := message.To(to); err != nil {
		return fmt.Errorf("build password reset email: %w", err)
	}
	message.Subject(subject)
	message.SetBodyString(mail.TypeTextPlain, body)

	if err := m.client.DialAndSendWithContext(ctx, message); err != nil {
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
