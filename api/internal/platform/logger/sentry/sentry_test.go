package sentry

import (
	"testing"
)

func TestNewRequiresDSN(t *testing.T) {
	if _, err := New(Options{}); err == nil {
		t.Fatal("expected error for empty DSN")
	}
}

func TestNewWithDSN(t *testing.T) {
	l, err := New(Options{DSN: "https://examplePublicKey@o0.ingest.sentry.io/0"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if l == nil {
		t.Fatal("nil logger")
	}
}
