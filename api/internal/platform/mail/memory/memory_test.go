package memory

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
)

func message(subject string) mail.Message {
	return mail.Message{
		From:    mail.Address{Email: "no-reply@example.com"},
		To:      []mail.Address{{Email: "ada@example.com"}},
		Subject: subject,
		Text:    "Open the link to choose a new password.",
	}
}

func TestSendRecordsMessages(t *testing.T) {
	transport := New()
	for _, subject := range []string{"first", "second"} {
		if _, err := transport.Send(context.Background(), message(subject)); err != nil {
			t.Fatalf("Send() error = %v", err)
		}
	}

	sent := transport.Messages()
	if len(sent) != 2 {
		t.Fatalf("Messages() returned %d messages, want 2", len(sent))
	}
	if got, want := sent[0].Subject, "first"; got != want {
		t.Errorf("Messages()[0].Subject = %q, want %q", got, want)
	}
	if got, want := sent[1].Subject, "second"; got != want {
		t.Errorf("Messages()[1].Subject = %q, want %q", got, want)
	}

	sent[0].Subject = "mutated"
	if got := transport.Messages()[0].Subject; got != "first" {
		t.Errorf("Messages() exposed its storage: got %q", got)
	}
}

func TestSendRejectsAnInvalidMessage(t *testing.T) {
	transport := New()

	msg := message("reset")
	msg.To = nil
	if _, err := transport.Send(context.Background(), msg); !errors.Is(err, mail.ErrInvalidMessage) {
		t.Fatalf("Send() error = %v, want ErrInvalidMessage", err)
	}
	if got := len(transport.Messages()); got != 0 {
		t.Errorf("Messages() returned %d messages, want none for an invalid message", got)
	}
}

func TestSendReturnsTheConfiguredFailureWithoutRecording(t *testing.T) {
	transport := New()
	transport.FailWith(mail.ErrUnavailable)

	if _, err := transport.Send(context.Background(), message("reset")); !errors.Is(err, mail.ErrUnavailable) {
		t.Fatalf("Send() error = %v, want ErrUnavailable", err)
	}
	if got := len(transport.Messages()); got != 0 {
		t.Errorf("Messages() returned %d messages, want none for a failed send", got)
	}
}

func TestSendDoesNotRecordWithACancelledContext(t *testing.T) {
	transport := New()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := transport.Send(ctx, message("reset")); !errors.Is(err, context.Canceled) {
		t.Fatalf("Send() error = %v, want context.Canceled", err)
	}
	if got := len(transport.Messages()); got != 0 {
		t.Errorf("Messages() returned %d messages, want none for a cancelled context", got)
	}
}

func TestSendIsSafeForConcurrentUse(t *testing.T) {
	transport := New()

	const senders = 8
	var wg sync.WaitGroup
	for i := 0; i < senders; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = transport.Send(context.Background(), message("reset"))
		}()
	}
	wg.Wait()

	if got := len(transport.Messages()); got != senders {
		t.Errorf("Messages() returned %d messages, want %d", got, senders)
	}
}
