package adapter

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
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

func TestMailerWithHostBuildsAClient(t *testing.T) {
	mailer, err := NewMailer(MailerConfig{
		Host:     "smtp.example.com",
		Port:     587,
		Username: "user",
		Password: "secret",
		From:     "no-reply@example.com",
		WebURL:   "https://sports.example",
		TLS:      true,
	})
	if err != nil {
		t.Fatalf("NewMailer() error = %v", err)
	}
	if mailer.client == nil {
		t.Fatal("client is nil, want an SMTP client")
	}
}
