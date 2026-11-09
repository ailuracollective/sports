package logger

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/rs/zerolog"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
)

// newTransport returns a logger transport writing into buf.
func newTransport(buf *bytes.Buffer) *Transport {
	l := zerolog.New(buf)
	return New(&l)
}

func validMessage() mail.Message {
	return mail.Message{
		From:    mail.Address{Name: "Sports", Email: "no-reply@example.com"},
		To:      []mail.Address{{Email: "ada@example.com"}},
		Subject: "Reset your Sports password",
		Text:    "Open https://sports.example/reset-password?token=abc",
	}
}

func TestSendLogsTheEnvelopeWithoutTheBody(t *testing.T) {
	var buf bytes.Buffer
	transport := newTransport(&buf)

	if _, err := transport.Send(context.Background(), validMessage()); err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	logged := buf.String()
	for _, want := range []string{"ada@example.com", "Reset your Sports password"} {
		if !strings.Contains(logged, want) {
			t.Errorf("log output does not contain %q:\n%s", want, logged)
		}
	}
	for _, secret := range []string{"reset-password?token=abc", "Open http"} {
		if strings.Contains(logged, secret) {
			t.Errorf("log output leaks message content %q:\n%s", secret, logged)
		}
	}
}

func TestSendDoesNotLogAnHTMLBody(t *testing.T) {
	var buf bytes.Buffer
	transport := newTransport(&buf)

	msg := validMessage()
	msg.Text = ""
	msg.HTML = `<a href="https://sports.example/reset-password?token=html">Reset</a>`
	if _, err := transport.Send(context.Background(), msg); err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if logged := buf.String(); strings.Contains(logged, "token=html") {
		t.Errorf("log output leaks the HTML body:\n%s", logged)
	}
}

func TestSendRejectsAnInvalidMessageWithoutLogging(t *testing.T) {
	var buf bytes.Buffer
	transport := newTransport(&buf)

	msg := validMessage()
	msg.To = nil
	if _, err := transport.Send(context.Background(), msg); !errors.Is(err, mail.ErrInvalidMessage) {
		t.Fatalf("Send() error = %v, want ErrInvalidMessage", err)
	}
	if buf.String() != "" {
		t.Errorf("invalid message was logged:\n%s", buf.String())
	}
}

func TestSendReturnsTheContextError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := newTransport(&bytes.Buffer{}).Send(ctx, validMessage()); !errors.Is(err, context.Canceled) {
		t.Fatalf("Send() error = %v, want context.Canceled", err)
	}
}
