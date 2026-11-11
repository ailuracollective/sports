package memory

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/logger"
)

func TestLevelsAreRecorded(t *testing.T) {
	l := New()
	ctx := context.Background()
	l.Debug(ctx, "d", nil)
	l.Info(ctx, "i", nil)
	l.Warn(ctx, "w", nil)
	l.Error(ctx, "e", nil)
	l.Fatal(ctx, "f", nil)

	got := l.Entries()
	if len(got) != 5 {
		t.Fatalf("entries = %d, want 5", len(got))
	}
	want := []logger.Level{logger.LevelDebug, logger.LevelInfo, logger.LevelWarn, logger.LevelError, logger.LevelFatal}
	wantMsg := []string{"d", "i", "w", "e", "f"}
	for i, e := range got {
		if e.Level != want[i] {
			t.Errorf("entry %d level = %q, want %q", i, e.Level, want[i])
		}
		if e.Message != wantMsg[i] {
			t.Errorf("entry %d message = %q, want %q", i, e.Message, wantMsg[i])
		}
	}
}

func TestFieldsAreCopied(t *testing.T) {
	l := New()
	ctx := context.Background()
	fields := logger.Fields{"k": "v"}
	l.Info(ctx, "msg", fields)
	fields["k"] = "mutated"
	got := l.Entries()[0].Fields
	if got["k"] != "v" {
		t.Errorf("field not copied: got %v", got["k"])
	}
}

func TestWriteLogsAtInfo(t *testing.T) {
	l := New()
	n, err := l.Write([]byte("hello\n"))
	if err != nil || n != 6 {
		t.Fatalf("Write = %d, %v", n, err)
	}
	got := l.Entries()
	if len(got) != 1 || got[0].Level != logger.LevelInfo || got[0].Message != "hello" {
		t.Fatalf("unexpected entry: %+v", got)
	}
}

func TestReset(t *testing.T) {
	l := New()
	l.Info(context.Background(), "m", nil)
	l.Reset()
	if len(l.Entries()) != 0 {
		t.Fatal("reset did not clear entries")
	}
}

func TestConcurrentUse(t *testing.T) {
	l := New()
	ctx := context.Background()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			l.Info(ctx, "msg", nil)
		}()
	}
	wg.Wait()
	if len(l.Entries()) != 50 {
		t.Fatalf("entries = %d, want 50", len(l.Entries()))
	}
}

func TestContextCancellationNotRequired(t *testing.T) {
	l := New()
	// memory logger ignores context; ensure it does not panic on nil-ish usage
	l.Info(context.Background(), "m", logger.Fields{"x": 1})
	if !strings.Contains(l.Entries()[0].Message, "m") {
		t.Fatal("message missing")
	}
}
