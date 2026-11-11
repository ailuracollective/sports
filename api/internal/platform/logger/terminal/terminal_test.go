package terminal

import (
	"bytes"
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/logger"
)

func TestWritesLevelAndMessage(t *testing.T) {
	var buf bytes.Buffer
	l := NewWithColor(&buf, false)
	l.Info(context.Background(), "hello", nil)
	out := buf.String()
	if !strings.Contains(out, "INFO") || !strings.Contains(out, "hello") {
		t.Fatalf("output missing level/message: %q", out)
	}
}

func TestWritesFields(t *testing.T) {
	var buf bytes.Buffer
	l := NewWithColor(&buf, false)
	l.Warn(context.Background(), "msg", logger.Fields{"k": "v"})
	out := buf.String()
	if !strings.Contains(out, "k=v") {
		t.Fatalf("output missing field: %q", out)
	}
}

func TestWriteMethod(t *testing.T) {
	var buf bytes.Buffer
	l := NewWithColor(&buf, false)
	n, err := l.Write([]byte("line\n"))
	if err != nil || n != 5 {
		t.Fatalf("Write = %d, %v", n, err)
	}
	if !strings.Contains(buf.String(), "line") {
		t.Fatalf("output missing: %q", buf.String())
	}
}

func TestColorOutput(t *testing.T) {
	var buf bytes.Buffer
	l := NewWithColor(&buf, true)
	l.Error(context.Background(), "boom", nil)
	if !strings.Contains(buf.String(), "\x1b[") {
		t.Fatalf("expected color codes: %q", buf.String())
	}
}

func TestNoColorOutput(t *testing.T) {
	var buf bytes.Buffer
	l := NewWithColor(&buf, false)
	l.Error(context.Background(), "boom", nil)
	if strings.Contains(buf.String(), "\x1b[") {
		t.Fatalf("unexpected color codes: %q", buf.String())
	}
}

func TestNilWriterDefaultsToGin(t *testing.T) {
	l := New(nil)
	if l.out == nil {
		t.Fatal("out is nil")
	}
}

func TestConcurrentUse(t *testing.T) {
	var buf bytes.Buffer
	l := NewWithColor(&buf, false)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); l.Info(context.Background(), "m", nil) }()
	}
	wg.Wait()
	if buf.Len() == 0 {
		t.Fatal("no output")
	}
}
