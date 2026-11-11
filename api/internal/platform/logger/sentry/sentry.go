// Package sentry provides a logger.Logger backed by the Sentry SDK — the
// production delivery.
//
// It is the only package in the logger family that imports
// github.com/getsentry/sentry-go. New initializes the SDK from a DSN, so a
// missing or malformed DSN fails startup instead of silently dropping events.
package sentry

import (
	"context"
	"fmt"
	"time"

	"github.com/getsentry/sentry-go"

	"github.com/ailuracollective/sports/api/internal/platform/logger"
)

// Logger reports entries to Sentry.
type Logger struct {
	ctx context.Context
}

// Options configure the Sentry client.
type Options struct {
	DSN         string
	Environment string
	Release     string
}

// New initializes the Sentry SDK with opts and returns a logger. An empty DSN
// is an error.
func New(opts Options) (*Logger, error) {
	if opts.DSN == "" {
		return nil, fmt.Errorf("sentry: DSN is required")
	}
	err := sentry.Init(sentry.ClientOptions{
		Dsn:         opts.DSN,
		Environment: opts.Environment,
		Release:     opts.Release,
	})
	if err != nil {
		return nil, fmt.Errorf("sentry: init: %w", err)
	}
	return &Logger{ctx: context.Background()}, nil
}

func (l *Logger) sentryLevel(level logger.Level) sentry.Level {
	switch level {
	case logger.LevelDebug:
		return sentry.LevelDebug
	case logger.LevelInfo:
		return sentry.LevelInfo
	case logger.LevelWarn:
		return sentry.LevelWarning
	case logger.LevelError:
		return sentry.LevelError
	case logger.LevelFatal:
		return sentry.LevelFatal
	default:
		return sentry.LevelInfo
	}
}

// log reports one entry.
func (l *Logger) log(ctx context.Context, level logger.Level, msg string, fields logger.Fields) {
	if ctx == nil {
		ctx = l.ctx
	}
	hub := sentry.GetHubFromContext(ctx)
	if hub == nil {
		hub = sentry.CurrentHub()
	}
	hub.WithScope(func(scope *sentry.Scope) {
		scope.SetLevel(l.sentryLevel(level))
		if len(fields) > 0 {
			sctx := make(sentry.Context, len(fields))
			for k, v := range fields {
				sctx[k] = v
			}
			scope.SetContext("fields", sctx)
		}
		sentry.CaptureMessage(msg)
	})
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
func (l *Logger) Flush(timeout time.Duration) {
	sentry.Flush(timeout)
}

func trimNewlineString(p []byte) string {
	if len(p) > 0 && p[len(p)-1] == '\n' {
		return string(p[:len(p)-1])
	}
	return string(p)
}
