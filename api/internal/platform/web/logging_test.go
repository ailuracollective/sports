package web

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/ailuracollective/sports/api/internal/platform/config"
)

// bufferLogger returns a JSON logger that writes its lines to buf.
func bufferLogger(buf *bytes.Buffer) zerolog.Logger {
	return zerolog.New(buf).Level(zerolog.DebugLevel)
}

// logEvents decodes the JSON lines written by a test logger.
func logEvents(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	events := make([]map[string]any, 0, len(lines))
	for _, line := range lines {
		if line == "" {
			continue
		}
		var event map[string]any
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatalf("log line %q is not valid JSON: %v", line, err)
		}
		events = append(events, event)
	}
	return events
}

// TestRequestLoggerFields checks the documented request fields and that the
// query string, where tokens can travel, never reaches the log.
func TestRequestLoggerFields(t *testing.T) {
	var buf bytes.Buffer
	r := gin.New()
	r.Use(RequestID(), RequestLogger(bufferLogger(&buf)))
	r.GET("/api/health", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	req := httptest.NewRequest(http.MethodGet, "/api/health?token=secret", nil)
	req.RemoteAddr = "192.0.2.7:1234"
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	id := rec.Header().Get(RequestIDHeader)
	if id == "" {
		t.Fatal("X-Request-ID = empty, want a correlation ID")
	}

	events := logEvents(t, &buf)
	if len(events) != 1 {
		t.Fatalf("log lines = %d, want 1: %s", len(events), buf.String())
	}

	want := map[string]any{
		"level":      "info",
		"request_id": id,
		"method":     http.MethodGet,
		"path":       "/api/health",
		"route":      "/api/health",
		"status":     float64(http.StatusOK),
		"client_ip":  "192.0.2.7",
		"body_size":  float64(2),
	}
	for field, value := range want {
		if got := events[0][field]; got != value {
			t.Errorf("%s = %v, want %v", field, got, value)
		}
	}
	if strings.Contains(buf.String(), "secret") {
		t.Errorf("log line leaked the query string: %s", buf.String())
	}
}

// TestRequestLoggerLevels checks the recommended level for each status class.
func TestRequestLoggerLevels(t *testing.T) {
	tests := []struct {
		name   string
		status int
		level  string
	}{
		{name: "success", status: http.StatusOK, level: "info"},
		{name: "client error", status: http.StatusNotFound, level: "warn"},
		{name: "server error", status: http.StatusInternalServerError, level: "error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			r := gin.New()
			r.Use(RequestID(), RequestLogger(bufferLogger(&buf)))
			r.GET("/api/thing", func(c *gin.Context) { c.Status(tt.status) })

			r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/thing", nil))

			events := logEvents(t, &buf)
			if len(events) != 1 {
				t.Fatalf("log lines = %d, want 1", len(events))
			}
			if got := events[0]["level"]; got != tt.level {
				t.Errorf("level = %v, want %v", got, tt.level)
			}
		})
	}
}

// TestRequestIDReusesInboundHeader checks that an upstream proxy's ID survives
// and is echoed to the client.
func TestRequestIDReusesInboundHeader(t *testing.T) {
	var buf bytes.Buffer
	r := gin.New()
	r.Use(RequestID(), RequestLogger(bufferLogger(&buf)))
	r.GET("/api/health", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	req.Header.Set(RequestIDHeader, "trace-abc_123.4")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if got := rec.Header().Get(RequestIDHeader); got != "trace-abc_123.4" {
		t.Errorf("X-Request-ID = %q, want the inbound ID", got)
	}
	events := logEvents(t, &buf)
	if len(events) != 1 || events[0]["request_id"] != "trace-abc_123.4" {
		t.Errorf("request_id = %v, want the inbound ID", events[0]["request_id"])
	}
}

// TestRequestIDGeneratesForUnsafeHeader checks that a hostile or oversized ID
// is replaced, so it cannot forge headers or log lines.
func TestRequestIDGeneratesForUnsafeHeader(t *testing.T) {
	inboundIDs := []string{"bad value", "bad\nvalue", strings.Repeat("a", maxRequestIDLength+1)}
	for i, inbound := range inboundIDs {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			r := gin.New()
			r.Use(RequestID())
			r.GET("/api/health", func(c *gin.Context) { c.Status(http.StatusOK) })

			req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
			req.Header.Set(RequestIDHeader, inbound)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			generated := rec.Header().Get(RequestIDHeader)
			if generated == inbound {
				t.Errorf("X-Request-ID = %q, want a generated ID", generated)
			}
			if len(generated) != 32 {
				t.Errorf("generated ID %q has length %d, want 32 hex characters", generated, len(generated))
			}
			for _, r := range generated {
				if !strings.ContainsRune("0123456789abcdef", r) {
					t.Fatalf("generated ID %q is not hex", generated)
				}
			}
		})
	}
}

// TestRequestLoggerLogsHandlerErrors checks that errors attached with c.Error
// become their own structured line.
func TestRequestLoggerLogsHandlerErrors(t *testing.T) {
	var buf bytes.Buffer
	r := gin.New()
	r.Use(RequestID(), RequestLogger(bufferLogger(&buf)))
	r.GET("/api/thing", func(c *gin.Context) {
		c.Error(errors.New("boom"))
		c.Status(http.StatusInternalServerError)
	})

	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/thing", nil))

	events := logEvents(t, &buf)
	if len(events) != 2 {
		t.Fatalf("log lines = %d, want 2: %s", len(events), buf.String())
	}
	if got := events[1]["message"]; got != "request error" {
		t.Errorf("message = %v, want %q", got, "request error")
	}
	if got := events[1]["error"]; got != "boom" {
		t.Errorf("error = %v, want %q", got, "boom")
	}
	if events[0]["request_id"] != events[1]["request_id"] {
		t.Errorf("request IDs differ: %v and %v", events[0]["request_id"], events[1]["request_id"])
	}
}

// TestRecoveryLogsPanic checks that a panic becomes a structured error line
// with the request ID and stack, and still answers 500.
func TestRecoveryLogsPanic(t *testing.T) {
	var buf bytes.Buffer
	logger := bufferLogger(&buf)
	r := gin.New()
	r.Use(RequestID(), RequestLogger(logger), Recovery(logger))
	r.GET("/panic", func(*gin.Context) { panic("boom") })

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panic", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if got := rec.Header().Get("Content-Type"); got != MediaType {
		t.Errorf("Content-Type = %q, want JSON:API %q", got, MediaType)
	}
	var body struct {
		Errors []struct {
			Code string `json:"code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body.Errors) != 1 || body.Errors[0].Code != "internal_error" {
		t.Errorf("body = %s, want a JSON:API internal_error document", rec.Body.String())
	}

	events := logEvents(t, &buf)
	if len(events) != 2 {
		t.Fatalf("log lines = %d, want 2: %s", len(events), buf.String())
	}
	panicEvent, requestEvent := events[0], events[1]
	if got := panicEvent["message"]; got != "panic recovered: boom" {
		t.Errorf("message = %v, want the recovered panic", got)
	}
	if got, _ := panicEvent["stack"].(string); got == "" {
		t.Error("stack is empty, want the panic stack")
	}
	for _, event := range events {
		if event["level"] != "error" {
			t.Errorf("level = %v, want error", event["level"])
		}
	}
	if panicEvent["request_id"] == "" || panicEvent["request_id"] != requestEvent["request_id"] {
		t.Errorf("request IDs differ: %v and %v", panicEvent["request_id"], requestEvent["request_id"])
	}
	if got := requestEvent["status"]; got != float64(http.StatusInternalServerError) {
		t.Errorf("request status = %v, want 500", got)
	}
}

// TestConsoleColors checks the ConsoleWriter color configuration: auto honors
// NO_COLOR, never disables colors and always overrides NO_COLOR.
func TestConsoleColors(t *testing.T) {
	t.Setenv("NO_COLOR", "1")

	tests := []struct {
		name      string
		color     string
		wantColor bool
	}{
		{name: "auto honors NO_COLOR", color: "auto", wantColor: false},
		{name: "never", color: "never", wantColor: false},
		{name: "always overrides NO_COLOR", color: "always", wantColor: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("NO_COLOR", "1")

			var buf bytes.Buffer
			logger, err := newLogger(config.Config{LogFormat: "console", LogColor: tt.color}, &buf)
			if err != nil {
				t.Fatalf("newLogger() error = %v", err)
			}
			logger.Info().Msg("hello")

			if got := strings.Contains(buf.String(), "\x1b["); got != tt.wantColor {
				t.Errorf("colorized = %v, want %v: %q", got, tt.wantColor, buf.String())
			}
		})
	}
}

// TestNewLoggerValidation checks that bad configuration stops startup and that
// empty values fall back to the documented defaults.
func TestNewLoggerValidation(t *testing.T) {
	previous := log.Logger
	t.Cleanup(func() { log.Logger = previous })

	tests := []struct {
		name    string
		cfg     config.Config
		wantErr bool
		level   zerolog.Level
	}{
		{name: "defaults", cfg: config.Config{}, level: zerolog.InfoLevel},
		{name: "console debug", cfg: config.Config{LogLevel: "debug", LogFormat: "console"}, level: zerolog.DebugLevel},
		{name: "unknown level", cfg: config.Config{LogLevel: "verbose"}, wantErr: true},
		{name: "unknown format", cfg: config.Config{LogFormat: "xml"}, wantErr: true},
		{name: "unknown color", cfg: config.Config{LogColor: "sometimes"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, err := NewLogger(tt.cfg)
			if tt.wantErr {
				if err == nil {
					t.Fatal("NewLogger() error = nil, want an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("NewLogger() error = %v", err)
			}
			if got := logger.GetLevel(); got != tt.level {
				t.Errorf("level = %v, want %v", got, tt.level)
			}
			if log.Logger.GetLevel() != tt.level {
				t.Error("NewLogger() did not install the global logger")
			}
		})
	}
}
