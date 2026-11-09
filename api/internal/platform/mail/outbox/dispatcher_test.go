package outbox_test

import (
	"context"
	"errors"
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
	"github.com/ailuracollective/sports/api/internal/platform/mail/memory"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox"
)

func testMessage() mail.Message {
	return mail.Message{
		From:    mail.Address{Email: "no-reply@example.com"},
		To:      []mail.Address{{Email: "ada@example.com"}},
		Subject: "Hello",
		Text:    "Body",
	}
}

type enqueuerStub struct {
	id       outbox.JobID
	err      error
	requests []outbox.Request
	tx       any
}

func (s *enqueuerStub) Enqueue(_ context.Context, req outbox.Request) (outbox.JobID, error) {
	s.requests = append(s.requests, req)
	return s.id, s.err
}

func (s *enqueuerStub) EnqueueInTx(_ context.Context, tx any, req outbox.Request) (outbox.JobID, error) {
	s.tx = tx
	return s.Enqueue(context.Background(), req)
}

func TestSendNowReturnsProviderAcceptance(t *testing.T) {
	transport := memory.New()
	dispatcher, err := outbox.New(transport, &enqueuerStub{})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	result, err := dispatcher.SendNow(context.Background(), testMessage())
	if err != nil {
		t.Fatalf("SendNow() error = %v", err)
	}
	if result.MessageID != "" {
		t.Errorf("MessageID = %q, want the empty result of the memory transport", result.MessageID)
	}
	if got := len(transport.Messages()); got != 1 {
		t.Fatalf("transport received %d messages, want 1", got)
	}
}

func TestSendNowReturnsProviderFailure(t *testing.T) {
	transport := memory.New()
	transport.FailWith(mail.ErrUnavailable)
	dispatcher, err := outbox.New(transport, &enqueuerStub{})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if _, err := dispatcher.SendNow(context.Background(), testMessage()); !errors.Is(err, mail.ErrUnavailable) {
		t.Fatalf("SendNow() error = %v, want mail.ErrUnavailable", err)
	}
	if got := len(transport.Messages()); got != 0 {
		t.Fatalf("transport recorded %d messages, want none", got)
	}
}

func TestSendNowRejectsInvalidMessage(t *testing.T) {
	dispatcher, err := outbox.New(memory.New(), &enqueuerStub{})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	invalid := testMessage()
	invalid.To = nil
	if _, err := dispatcher.SendNow(context.Background(), invalid); !errors.Is(err, mail.ErrInvalidMessage) {
		t.Fatalf("SendNow() error = %v, want mail.ErrInvalidMessage", err)
	}
}

func TestEnqueueReturnsThePersistedIdentifier(t *testing.T) {
	stub := &enqueuerStub{id: "job-1"}
	dispatcher, err := outbox.New(memory.New(), stub)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := outbox.Request{Message: testMessage(), Key: " reset:ada "}
	id, err := dispatcher.Enqueue(context.Background(), req)
	if err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	if id != "job-1" {
		t.Fatalf("Enqueue() id = %q, want %q", id, "job-1")
	}
	if len(stub.requests) != 1 {
		t.Fatalf("enqueuer received %d requests, want 1", len(stub.requests))
	}
	if stub.requests[0].Key != " reset:ada " {
		t.Errorf("enqueuer key = %q, want the request key unchanged", stub.requests[0].Key)
	}
}

func TestEnqueueReturnsNoIdentifierWhenPersistenceFails(t *testing.T) {
	stub := &enqueuerStub{err: errors.New("disk full")}
	dispatcher, err := outbox.New(memory.New(), stub)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	id, err := dispatcher.Enqueue(context.Background(), outbox.Request{Message: testMessage()})
	if err == nil {
		t.Fatal("Enqueue() error = nil, want a persistence failure")
	}
	if id != "" {
		t.Fatalf("Enqueue() id = %q, want empty when persistence failed", id)
	}
}

func TestEnqueueValidatesBeforePersisting(t *testing.T) {
	stub := &enqueuerStub{id: "job-1"}
	dispatcher, err := outbox.New(memory.New(), stub)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	id, err := dispatcher.Enqueue(context.Background(), outbox.Request{Message: mail.Message{}})
	if !errors.Is(err, outbox.ErrInvalidRequest) {
		t.Fatalf("Enqueue() error = %v, want outbox.ErrInvalidRequest", err)
	}
	if id != "" {
		t.Fatalf("Enqueue() id = %q, want empty for a rejected request", id)
	}
	if len(stub.requests) != 0 {
		t.Fatalf("enqueuer received %d requests, want none", len(stub.requests))
	}
}

func TestNewRequiresBothDependencies(t *testing.T) {
	if _, err := outbox.New(nil, &enqueuerStub{}); err == nil {
		t.Error("New() with a nil transport error = nil, want an error")
	}
	if _, err := outbox.New(memory.New(), nil); err == nil {
		t.Error("New() with a nil enqueuer error = nil, want an error")
	}
}
