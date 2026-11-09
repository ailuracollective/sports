package adapter

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
	"github.com/ailuracollective/sports/api/internal/platform/mail/memory"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox"
)

// recordingDispatcher records both dispatch paths so a test can prove password
// reset uses only the immediate one.
type recordingDispatcher struct {
	sent     []mail.Message
	enqueued []outbox.Request
	err      error
}

func (d *recordingDispatcher) SendNow(_ context.Context, msg mail.Message) (mail.Result, error) {
	if d.err != nil {
		return mail.Result{}, d.err
	}
	d.sent = append(d.sent, msg)
	return mail.Result{}, nil
}

func (d *recordingDispatcher) Enqueue(_ context.Context, req outbox.Request) (outbox.JobID, error) {
	d.enqueued = append(d.enqueued, req)
	return "job-1", nil
}

func newTestNotifier(t *testing.T, dispatcher outbox.Dispatcher) *PasswordResetNotifier {
	t.Helper()
	notifier, err := NewPasswordResetNotifier(PasswordResetNotifierConfig{
		From:       "Sports <no-reply@example.com>",
		WebURL:     "https://sports.example/",
		Dispatcher: dispatcher,
	})
	if err != nil {
		t.Fatalf("NewPasswordResetNotifier() error = %v", err)
	}
	return notifier
}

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

func TestNotifierSendsNowInsteadOfEnqueueing(t *testing.T) {
	dispatcher := &recordingDispatcher{}
	notifier := newTestNotifier(t, dispatcher)

	expiresAt := time.Date(2026, 2, 1, 10, 30, 0, 0, time.UTC)
	if err := notifier.SendPasswordReset(context.Background(), "ada@example.com", "Ada", "tok+/=", expiresAt); err != nil {
		t.Fatalf("SendPasswordReset() error = %v", err)
	}

	if len(dispatcher.enqueued) != 0 {
		t.Fatalf("enqueued = %+v, want none: an expiring token must be sent now", dispatcher.enqueued)
	}
	if len(dispatcher.sent) != 1 {
		t.Fatalf("dispatcher sent %d messages, want 1", len(dispatcher.sent))
	}
	message := dispatcher.sent[0]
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
	if !strings.Contains(message.Text, "2026-02-01T10:30:00Z") {
		t.Errorf("Text does not contain the expiry:\n%s", message.Text)
	}
}

func TestNotifierComposesWithTheSharedDispatcher(t *testing.T) {
	transport := memory.New()
	dispatcher, err := outbox.New(transport, panicEnqueuer{})
	if err != nil {
		t.Fatalf("outbox.New() error = %v", err)
	}
	notifier := newTestNotifier(t, dispatcher)

	if err := notifier.SendPasswordReset(context.Background(), "ada@example.com", "Ada", "token", time.Now()); err != nil {
		t.Fatalf("SendPasswordReset() error = %v", err)
	}
	if got := len(transport.Messages()); got != 1 {
		t.Errorf("transport received %d messages, want 1", got)
	}
}

// panicEnqueuer fails the test if password reset takes the deferred path.
type panicEnqueuer struct{}

func (panicEnqueuer) Enqueue(context.Context, outbox.Request) (outbox.JobID, error) {
	panic("password reset must not enqueue")
}

func (panicEnqueuer) EnqueueInTx(context.Context, any, outbox.Request) (outbox.JobID, error) {
	panic("password reset must not enqueue")
}

func TestNotifierDropsAnUnsafeDisplayName(t *testing.T) {
	dispatcher := &recordingDispatcher{}
	notifier := newTestNotifier(t, dispatcher)

	injected := "Ada\r\nBcc: attacker@example.com"
	if err := notifier.SendPasswordReset(context.Background(), "ada@example.com", injected, "token", time.Now()); err != nil {
		t.Fatalf("SendPasswordReset() error = %v, want the mail to still be sent", err)
	}

	message := dispatcher.sent[0]
	if got := message.To[0].Name; got != "" {
		t.Errorf("To[0].Name = %q, want it dropped", got)
	}
	if strings.Contains(message.Text, "Bcc:") {
		t.Errorf("Text carries the injected display name:\n%s", message.Text)
	}
}

func TestNotifierPropagatesDispatcherFailures(t *testing.T) {
	dispatcher := &recordingDispatcher{err: mail.ErrUnavailable}
	notifier := newTestNotifier(t, dispatcher)

	err := notifier.SendPasswordReset(context.Background(), "ada@example.com", "Ada", "token", time.Now())
	if !errors.Is(err, mail.ErrUnavailable) {
		t.Errorf("SendPasswordReset() error = %v, want ErrUnavailable", err)
	}
}

func TestNewPasswordResetNotifierRejectsAnInvalidFrom(t *testing.T) {
	if _, err := NewPasswordResetNotifier(PasswordResetNotifierConfig{
		From:       "not-an-address",
		WebURL:     "https://sports.example",
		Dispatcher: &recordingDispatcher{},
	}); err == nil {
		t.Fatal("NewPasswordResetNotifier() error = nil, want an error for an invalid sender")
	}
}

func TestNewPasswordResetNotifierRequiresADispatcher(t *testing.T) {
	if _, err := NewPasswordResetNotifier(PasswordResetNotifierConfig{
		From:   "no-reply@example.com",
		WebURL: "https://sports.example",
	}); err == nil {
		t.Fatal("NewPasswordResetNotifier() error = nil, want an error for a nil dispatcher")
	}
}
