// Package memory provides an in-memory logger.Logger for tests.
//
// A Logger records entries instead of writing to a terminal or network, so
// tests assert on what a caller logged without a terminal or Sentry. It is
// safe for concurrent use.
package memory

import (
	"context"
	"sync"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/logger"
)

// Logger is an in-memory logger.Logger for tests.
type Logger struct {
	mu      sync.Mutex
	entries []logger.Entry
	now     func() time.Time
}

// New returns an empty in-memory logger.
func New() *Logger {
	return &Logger{now: time.Now}
}

// Entries returns a copy of the recorded entries, in recording order.
func (l *Logger) Entries() []logger.Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]logger.Entry, len(l.entries))
	copy(out, l.entries)
	return out
}

// Reset discards all recorded entries.
func (l *Logger) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = nil
}

// FailWith is a no-op kept for parity with other memory adapters; the memory
// logger never fails.
func (l *Logger) FailWith(_ error) {}

// record stores one entry.
func (l *Logger) record(ctx context.Context, level logger.Level, msg string, fields logger.Fields) {
	_ = ctx
	l.mu.Lock()
	defer l.mu.Unlock()
	entry := logger.Entry{
		Time:    l.now().UTC(),
		Level:   level,
		Message: msg,
		Fields:  cloneFields(fields),
	}
	l.entries = append(l.entries, entry)
}

// Debug logs at debug severity.
func (l *Logger) Debug(ctx context.Context, msg string, fields logger.Fields) {
	l.record(ctx, logger.LevelDebug, msg, fields)
}

// Info logs at info severity.
func (l *Logger) Info(ctx context.Context, msg string, fields logger.Fields) {
	l.record(ctx, logger.LevelInfo, msg, fields)
}

// Warn logs at warn severity.
func (l *Logger) Warn(ctx context.Context, msg string, fields logger.Fields) {
	l.record(ctx, logger.LevelWarn, msg, fields)
}

// Error logs at error severity.
func (l *Logger) Error(ctx context.Context, msg string, fields logger.Fields) {
	l.record(ctx, logger.LevelError, msg, fields)
}

// Fatal logs at fatal severity.
func (l *Logger) Fatal(ctx context.Context, msg string, fields logger.Fields) {
	l.record(ctx, logger.LevelFatal, msg, fields)
}

// Write implements io.Writer and logs at info severity.
func (l *Logger) Write(p []byte) (int, error) {
	l.Info(context.Background(), trimNewlineString(p), nil)
	return len(p), nil
}

// Flush delivers buffered entries.
func (l *Logger) Flush(_ time.Duration) {}

func cloneFields(in logger.Fields) logger.Fields {
	if in == nil {
		return nil
	}
	out := make(logger.Fields, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func trimNewlineString(p []byte) string {
	if len(p) > 0 && p[len(p)-1] == '\n' {
		return string(p[:len(p)-1])
	}
	return string(p)
}
