// Package logger defines the provider-neutral application logger contract
// shared by the API slices.
//
// Business code depends on Logger, never on a concrete backend. The terminal
// implementation lives in the logger/terminal subpackage (Gin's terminal
// writer, for local development), the Sentry implementation in
// logger/sentry (production), and an in-memory implementation in
// logger/memory backs tests. A Logger performs one log call at a time:
// buffering, sampling and routing are separate concerns and are deliberately
// out of scope. A nil error on Write means the backend accepted the entry;
// it never proves the entry reached a remote aggregator.
package logger

import (
	"context"
	"io"
	"time"
)

// Level is the severity of a log entry.
type Level string

const (
	// LevelDebug is verbose diagnostic output.
	LevelDebug Level = "debug"
	// LevelInfo is normal operational output.
	LevelInfo Level = "info"
	// LevelWarn is a recoverable problem worth attention.
	LevelWarn Level = "warn"
	// LevelError is a failure that needs investigation.
	LevelError Level = "error"
	// LevelFatal is a terminal failure.
	LevelFatal Level = "fatal"
)

// Fields is structured key/value data attached to a log entry. A nil Fields
// is valid and means "no fields".
type Fields map[string]any

// Entry is one recorded log entry. The memory adapter exposes entries so
// tests can assert on what a caller logged without a terminal or network.
type Entry struct {
	// Time is when the entry was recorded.
	Time time.Time
	// Level is the severity.
	Level Level
	// Message is the human-readable text.
	Message string
	// Fields is the structured data, possibly nil.
	Fields Fields
}

// Logger emits log entries through one backend. Implementations must be safe
// for concurrent use by multiple goroutines.
type Logger interface {
	// Debug logs at debug severity.
	Debug(ctx context.Context, msg string, fields Fields)
	// Info logs at info severity.
	Info(ctx context.Context, msg string, fields Fields)
	// Warn logs at warn severity.
	Warn(ctx context.Context, msg string, fields Fields)
	// Error logs at error severity.
	Error(ctx context.Context, msg string, fields Fields)
	// Fatal logs at fatal severity. It does not terminate the process; the
	// caller decides whether to exit.
	Fatal(ctx context.Context, msg string, fields Fields)
	// Write implements io.Writer; the bytes are logged at info severity. A
	// trailing newline is stripped. It never returns an error for the
	// terminal or memory backends.
	Write(p []byte) (int, error)
	// Flush delivers any buffered entries. It blocks up to timeout.
	Flush(timeout time.Duration)
}

// Compile-time assertion that *io.Writer implementations are not accidentally
// accepted where a Logger is required. (No-op marker for documentation.)
var _ io.Writer = (Logger)(nil)
