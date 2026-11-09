package adapter

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
)

func TestPasswordResetEmailContainsTheLink(t *testing.T) {
	expiresAt := time.Date(2026, 2, 1, 10, 30, 0, 0, time.UTC)
	subject, body := passwordResetEmail("https://sports.example/", "Ada", "tok+/=", expiresAt)

	if got, want := subject, "Reset your Sports password"; got != want {
		t.Errorf("subject = %q, want %q", got, want)
	}
	for _, want := range []string{
		"Hi Ada,",
		"https://sports.example/reset-password?token=tok%2B%2F%3D",
		"2026-02-01T10:30:00Z",
		"ignore this email",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body does not contain %q:\n%s", want, body)
		}
	}
}

func TestPasswordResetEmailWithoutName(t *testing.T) {
	_, body := passwordResetEmail("https://sports.example", "", "token", time.Now())

	if !strings.HasPrefix(body, "Hi,\n") {
		t.Errorf("body starts with %q, want a generic greeting", strings.SplitN(body, "\n", 2)[0])
	}
}

func TestMailerWithoutHostLogsTheLinkInsteadOfSending(t *testing.T) {
	mailer, err := NewMailer(MailerConfig{
		From:   "no-reply@example.com",
		WebURL: "https://sports.example",
	})
	if err != nil {
		t.Fatalf("NewMailer() error = %v", err)
	}

	var logged []string
	mailer.logf = func(format string, args ...any) {
		logged = append(logged, fmt.Sprintf(format, args...))
	}

	expiresAt := time.Date(2026, 2, 1, 10, 30, 0, 0, time.UTC)
	if err := mailer.SendPasswordReset(context.Background(), "ada@example.com", "Ada", "token-1", expiresAt); err != nil {
		t.Fatalf("SendPasswordReset() error = %v", err)
	}
	if len(logged) != 1 {
		t.Fatalf("logged = %v, want one line", logged)
	}
	if !strings.Contains(logged[0], "ada@example.com") || !strings.Contains(logged[0], "token-1") {
		t.Errorf("log = %q, want the address and the reset link", logged[0])
	}
}

func TestMailerSendsThroughTheTransport(t *testing.T) {
	transport := &recordingTransport{}
	mailer, err := NewMailer(MailerConfig{
		From:      "Sports <no-reply@example.com>",
		WebURL:    "https://sports.example/",
		Transport: transport,
	})
	if err != nil {
		t.Fatalf("NewMailer() error = %v", err)
	}

	expiresAt := time.Date(2026, 2, 1, 10, 30, 0, 0, time.UTC)
	if err := mailer.SendPasswordReset(context.Background(), "ada@example.com", "Ada", "tok+/=", expiresAt); err != nil {
		t.Fatalf("SendPasswordReset() error = %v", err)
	}

	sent := transport.messages()
	if len(sent) != 1 {
		t.Fatalf("transport received %d messages, want 1", len(sent))
	}
	message := sent[0]
	if got, want := message.From, (mail.Address{Name: "Sports", Email: "no-reply@example.com"}); got != want {
		t.Errorf("From = %+v, want %+v", got, want)
	}
	if got, want := message.To, []mail.Address{{Name: "Ada", Email: "ada@example.com"}}; len(got) != 1 || got[0] != want[0] {
		t.Errorf("To = %+v, want %+v", got, want)
	}
	if got, want := message.Subject, "Reset your Sports password"; got != want {
		t.Errorf("Subject = %q, want %q", got, want)
	}
	if !strings.Contains(message.Text, "https://sports.example/reset-password?token=tok%2B%2F%3D") {
		t.Errorf("Text does not contain the reset link:\n%s", message.Text)
	}
}

func TestMailerDropsAnUnsafeDisplayName(t *testing.T) {
	transport := &recordingTransport{}
	mailer, err := NewMailer(MailerConfig{
		From:      "no-reply@example.com",
		WebURL:    "https://sports.example",
		Transport: transport,
	})
	if err != nil {
		t.Fatalf("NewMailer() error = %v", err)
	}

	injected := "Ada\r\nBcc: attacker@example.com"
	if err := mailer.SendPasswordReset(context.Background(), "ada@example.com", injected, "token", time.Now()); err != nil {
		t.Fatalf("SendPasswordReset() error = %v, want the mail to still be sent", err)
	}

	message := transport.messages()[0]
	if got := message.To[0].Name; got != "" {
		t.Errorf("To[0].Name = %q, want it dropped", got)
	}
	if strings.Contains(message.Text, "Bcc:") {
		t.Errorf("Text carries the injected display name:\n%s", message.Text)
	}
}

func TestMailerPropagatesTransportFailures(t *testing.T) {
	mailer, err := NewMailer(MailerConfig{
		From:      "no-reply@example.com",
		WebURL:    "https://sports.example",
		Transport: &recordingTransport{err: mail.ErrUnavailable},
	})
	if err != nil {
		t.Fatalf("NewMailer() error = %v", err)
	}

	err = mailer.SendPasswordReset(context.Background(), "ada@example.com", "Ada", "token", time.Now())
	if !errors.Is(err, mail.ErrUnavailable) {
		t.Errorf("SendPasswordReset() error = %v, want ErrUnavailable", err)
	}
}

func TestNewMailerRejectsAnInvalidFrom(t *testing.T) {
	if _, err := NewMailer(MailerConfig{
		From:      "not-an-address",
		WebURL:    "https://sports.example",
		Transport: &recordingTransport{},
	}); err == nil {
		t.Fatal("NewMailer() error = nil, want an error for an invalid sender")
	}
	// Without a transport the sender is never used, so a malformed SMTP_FROM
	// must not stop an API that only logs the reset link.
	if _, err := NewMailer(MailerConfig{From: "not-an-address", WebURL: "https://sports.example"}); err != nil {
		t.Fatalf("NewMailer() error = %v, want nil without a transport", err)
	}
}

// recordingTransport records what a Mailer hands to the contract.
type recordingTransport struct {
	mu   sync.Mutex
	sent []mail.Message
	err  error
}

func (r *recordingTransport) Send(_ context.Context, msg mail.Message) (mail.Result, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return mail.Result{}, r.err
	}
	r.sent = append(r.sent, msg)
	return mail.Result{}, nil
}

func (r *recordingTransport) messages() []mail.Message {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]mail.Message(nil), r.sent...)
}
