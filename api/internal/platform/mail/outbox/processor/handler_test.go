package processor_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox/processor"
)

const handlerPath = "/internal/mail/process"

func newEngine(t *testing.T, worker *processor.Processor, token string) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	handler, err := processor.Handler(worker, token)
	if err != nil {
		t.Fatalf("Handler() error = %v", err)
	}
	r := gin.New()
	r.POST(handlerPath, handler)
	return r
}

func request(r *gin.Engine, authorization string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, handlerPath, nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	r.ServeHTTP(rec, req)
	return rec
}

func TestHandlerRejectsAMissingOrWrongToken(t *testing.T) {
	token := strings.Repeat("s", processor.MinTokenLength)
	store := &storeStub{claimJobs: []outbox.Job{testJob("job-1", 1, 5)}}
	transport := &transportStub{}
	r := newEngine(t, newProcessor(t, store, transport, processor.Options{}), token)

	cases := map[string]string{
		"missing": "",
		"wrong":   "Bearer " + strings.Repeat("x", processor.MinTokenLength),
		"scheme":  "Basic " + token,
	}
	for name, header := range cases {
		t.Run(name, func(t *testing.T) {
			rec := request(r, header)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
			}
			if rec.Header().Get("WWW-Authenticate") == "" {
				t.Error("WWW-Authenticate header is empty")
			}
		})
	}
	if len(transport.messages) != 0 {
		t.Fatalf("an unauthenticated call sent %d messages, want none", len(transport.messages))
	}
}

func TestHandlerRunsTheWorkerWithAValidToken(t *testing.T) {
	token := strings.Repeat("s", processor.MinTokenLength)
	store := &storeStub{claimJobs: []outbox.Job{testJob("job-1", 1, 5)}}
	transport := &transportStub{}
	r := newEngine(t, newProcessor(t, store, transport, processor.Options{}), token)

	rec := request(r, "Bearer "+token)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var report processor.Report
	if err := json.Unmarshal(rec.Body.Bytes(), &report); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if report.Sent != 1 || report.Claimed != 1 {
		t.Errorf("report = %+v, want one claimed and one sent job", report)
	}
	if len(transport.messages) != 1 {
		t.Fatalf("transport received %d messages, want 1", len(transport.messages))
	}
}

func TestHandlerAnswersServerErrorWhenTheStoreFails(t *testing.T) {
	token := strings.Repeat("s", processor.MinTokenLength)
	store := &storeStub{claimErr: errors.New("database is locked")}
	r := newEngine(t, newProcessor(t, store, &transportStub{}, processor.Options{}), token)

	rec := request(r, "Bearer "+token)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if body.Error != "internal_error" {
		t.Fatalf("error = %q, want the generic internal_error without the store detail", body.Error)
	}
}

func TestHandlerRequiresAProcessorAndAStrongToken(t *testing.T) {
	if _, err := processor.Handler(nil, strings.Repeat("s", processor.MinTokenLength)); err == nil {
		t.Error("Handler(nil, token) error = nil, want a processor error")
	}
	if _, err := processor.Handler(newProcessor(t, &storeStub{}, &transportStub{}, processor.Options{}), "short"); err == nil {
		t.Errorf("Handler(p, short token) error = nil, want a minimum length of %d", processor.MinTokenLength)
	}
}
