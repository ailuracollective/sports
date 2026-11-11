// Package terminal provides a logger.Logger that writes human-readable,
// colorized lines to an io.Writer — Gin's terminal delivery for local
// development.
//
// It is the only package in the logger family that imports gin; the writer
// defaults to gin.DefaultWriter so output lands where Gin's own debug output
// does. Colors follow gin's color mode.
package terminal

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/logger"
)

const (
	colorReset  = "\x1b[0m"
	colorDebug  = "\x1b[36m"
	colorInfo   = "\x1b[32m"
	colorWarn   = "\x1b[33m"
	colorError  = "\x1b[31m"
	colorFatal  = "\x1b[35m"
	colorFields = "\x1b[90m"
)

// Logger writes human-readable lines to out.
type Logger struct {
	mu    sync.Mutex
	out   io.Writer
	now   func() time.Time
	color bool
}

// New returns a terminal logger writing to out. A nil out falls back to
// gin.DefaultWriter.
func New(out io.Writer) *Logger {
	if out == nil {
		out = gin.DefaultWriter
	}
	return &Logger{out: out, now: time.Now, color: true}
}

// NewWithColor returns a terminal logger with explicit color control.
func NewWithColor(out io.Writer, color bool) *Logger {
	if out == nil {
		out = gin.DefaultWriter
	}
	return &Logger{out: out, now: time.Now, color: color}
}

func (l *Logger) colorFor(level logger.Level) string {
	if !l.color {
		return ""
	}
	switch level {
	case logger.LevelDebug:
		return colorDebug
	case logger.LevelInfo:
		return colorInfo
	case logger.LevelWarn:
		return colorWarn
	case logger.LevelError:
		return colorError
	case logger.LevelFatal:
		return colorFatal
	}
	return ""
}

func (l *Logger) log(_ context.Context, level logger.Level, msg string, fields logger.Fields) {
	l.mu.Lock()
	defer l.mu.Unlock()

	ts := l.now().UTC().Format(time.RFC3339)
	color := l.colorFor(level)
	reset := ""
	if color != "" {
		reset = colorReset
	}
	line := fmt.Sprintf("%s%s [%s] %s%s", color, ts, strings.ToUpper(string(level)), msg, reset)
	if len(fields) > 0 {
		parts := make([]string, 0, len(fields))
		for k, v := range fields {
			parts = append(parts, fmt.Sprintf("%s=%v", k, v))
		}
		if l.color {
			line += " " + colorFields + strings.Join(parts, " ") + colorReset
		} else {
			line += " " + strings.Join(parts, " ")
		}
	}
	fmt.Fprintln(l.out, line)
}

// Debug logs at debug severity.
func (l *Logger) Debug(ctx context.Context, msg string, fields logger.Fields) {
	l.log(ctx, logger.LevelDebug, msg, fields)
}

// Info logs at info severity.
func (l *Logger) Info(ctx context.Context, msg string, fields logger.Fields) {
	l.log(ctx, logger.LevelInfo, msg, fields)
}

// Warn logs at warn severity.
func (l *Logger) Warn(ctx context.Context, msg string, fields logger.Fields) {
	l.log(ctx, logger.LevelWarn, msg, fields)
}

// Error logs at error severity.
func (l *Logger) Error(ctx context.Context, msg string, fields logger.Fields) {
	l.log(ctx, logger.LevelError, msg, fields)
}

// Fatal logs at fatal severity.
func (l *Logger) Fatal(ctx context.Context, msg string, fields logger.Fields) {
	l.log(ctx, logger.LevelFatal, msg, fields)
}

// Write implements io.Writer and logs at info severity.
func (l *Logger) Write(p []byte) (int, error) {
	l.Info(context.Background(), trimNewlineString(p), nil)
	return len(p), nil
}

// Flush delivers buffered entries.
func (l *Logger) Flush(_ time.Duration) {}

func trimNewlineString(p []byte) string {
	if len(p) > 0 && p[len(p)-1] == '\n' {
		return string(p[:len(p)-1])
	}
	return string(p)
}
