package idempotency

import (
	"errors"
	"strings"
	"testing"
)

func testRequest() Request {
	return Request{
		Scope:  "teams.create",
		Actor:  "user-1",
		Key:    "client-key-1",
		Method: "POST",
		Route:  "/api/teams",
		Body:   []byte(`{"name":"Alpha"}`),
	}
}

func TestRequestFingerprintIsDeterministic(t *testing.T) {
	request := testRequest()
	if got, want := request.fingerprint(), testRequest().fingerprint(); got != want {
		t.Fatalf("fingerprint = %q, want %q", got, want)
	}
	if len(request.fingerprint()) != 64 {
		t.Fatalf("fingerprint is not a SHA-256 hex digest: %q", request.fingerprint())
	}
}

func TestRequestFingerprintCoversRequestContent(t *testing.T) {
	base := testRequest().fingerprint()
	for _, tc := range []struct {
		name   string
		mutate func(*Request)
	}{
		{name: "method", mutate: func(r *Request) { r.Method = "PUT" }},
		{name: "route", mutate: func(r *Request) { r.Route = "/api/teams/1" }},
		{name: "body", mutate: func(r *Request) { r.Body = []byte(`{"name":"Beta"}`) }},
		{name: "body length", mutate: func(r *Request) { r.Body = append(r.Body, ' ') }},
		{name: "upper case body", mutate: func(r *Request) { r.Body = []byte(`{"name":"ALPHA"}`) }},
	} {
		request := testRequest()
		tc.mutate(&request)
		if request.fingerprint() == base {
			t.Errorf("%s did not change the fingerprint", tc.name)
		}
	}
}

func TestRequestFingerprintExcludesScopeActorAndKey(t *testing.T) {
	base := testRequest().fingerprint()
	for _, tc := range []struct {
		name   string
		mutate func(*Request)
	}{
		{name: "scope", mutate: func(r *Request) { r.Scope = "teams.update" }},
		{name: "actor", mutate: func(r *Request) { r.Actor = "user-2" }},
		{name: "key", mutate: func(r *Request) { r.Key = "client-key-2" }},
	} {
		request := testRequest()
		tc.mutate(&request)
		if request.fingerprint() != base {
			t.Errorf("%s changed the fingerprint", tc.name)
		}
	}
}

func TestRequestFingerprintSeparatesFields(t *testing.T) {
	moved := Request{Method: "POS", Route: "T/api/teams", Body: []byte(`{"name":"Alpha"}`)}
	if testRequest().fingerprint() == moved.fingerprint() {
		t.Fatal("moving bytes between method and route produced the same fingerprint")
	}

	grown := Request{Method: "POST", Route: "/ab", Body: []byte("x")}
	short := Request{Method: "POST", Route: "/a", Body: []byte("bx")}
	if grown.fingerprint() == short.fingerprint() {
		t.Fatal("moving bytes between route and body produced the same fingerprint")
	}
}

func TestRequestStorageKeyIsScopedAndOpaque(t *testing.T) {
	request := testRequest()
	key := request.storageKey()
	if key != testRequest().storageKey() {
		t.Fatal("storage key is not deterministic")
	}
	if !strings.HasPrefix(key, storageKeyPrefix) {
		t.Fatalf("storage key %q lacks the version prefix", key)
	}
	if strings.Contains(key, request.Key) {
		t.Fatalf("storage key %q exposes the client key", key)
	}
	if len(key) != len(storageKeyPrefix)+64 {
		t.Fatalf("storage key %q is not a SHA-256 hex digest", key)
	}

	for _, tc := range []struct {
		name   string
		mutate func(*Request)
	}{
		{name: "scope", mutate: func(r *Request) { r.Scope = "teams.update" }},
		{name: "actor", mutate: func(r *Request) { r.Actor = "user-2" }},
		{name: "key", mutate: func(r *Request) { r.Key = "client-key-2" }},
	} {
		other := testRequest()
		tc.mutate(&other)
		if other.storageKey() == key {
			t.Errorf("%s did not change the storage key", tc.name)
		}
	}

	for _, tc := range []struct {
		name   string
		mutate func(*Request)
	}{
		{name: "method", mutate: func(r *Request) { r.Method = "PUT" }},
		{name: "route", mutate: func(r *Request) { r.Route = "/api/teams/1" }},
		{name: "body", mutate: func(r *Request) { r.Body = []byte(`{"name":"Beta"}`) }},
	} {
		other := testRequest()
		tc.mutate(&other)
		if other.storageKey() != key {
			t.Errorf("%s changed the storage key; only scope, actor and key may", tc.name)
		}
	}
}

func TestRequestValidation(t *testing.T) {
	if err := testRequest().validate(1 << 20); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}

	tooLong := strings.Repeat("a", MaxKeyLength+1)
	for _, tc := range []struct {
		name    string
		mutate  func(*Request)
		maxBody int
	}{
		{name: "empty scope", mutate: func(r *Request) { r.Scope = "" }, maxBody: 1024},
		{name: "upper case scope", mutate: func(r *Request) { r.Scope = "Teams" }, maxBody: 1024},
		{name: "scope with colon", mutate: func(r *Request) { r.Scope = "teams:create" }, maxBody: 1024},
		{name: "empty actor", mutate: func(r *Request) { r.Actor = "" }, maxBody: 1024},
		{name: "actor with space", mutate: func(r *Request) { r.Actor = "user 1" }, maxBody: 1024},
		{name: "actor with control", mutate: func(r *Request) { r.Actor = "user\n1" }, maxBody: 1024},
		{name: "actor too long", mutate: func(r *Request) { r.Actor = strings.Repeat("a", MaxActorLength+1) }, maxBody: 1024},
		{name: "empty key", mutate: func(r *Request) { r.Key = "" }, maxBody: 1024},
		{name: "key with space", mutate: func(r *Request) { r.Key = "client key" }, maxBody: 1024},
		{name: "key with control", mutate: func(r *Request) { r.Key = "client\x00key" }, maxBody: 1024},
		{name: "key too long", mutate: func(r *Request) { r.Key = tooLong }, maxBody: 1024},
		{name: "key not ASCII", mutate: func(r *Request) { r.Key = "clé" }, maxBody: 1024},
		{name: "lower case method", mutate: func(r *Request) { r.Method = "post" }, maxBody: 1024},
		{name: "empty method", mutate: func(r *Request) { r.Method = "" }, maxBody: 1024},
		{name: "method too long", mutate: func(r *Request) { r.Method = strings.Repeat("A", maxMethodLength+1) }, maxBody: 1024},
		{name: "empty route", mutate: func(r *Request) { r.Route = "" }, maxBody: 1024},
		{name: "route without slash", mutate: func(r *Request) { r.Route = "api/teams" }, maxBody: 1024},
		{name: "route with space", mutate: func(r *Request) { r.Route = "/api/teams " }, maxBody: 1024},
		{name: "route too long", mutate: func(r *Request) { r.Route = "/" + strings.Repeat("a", MaxRouteLength) }, maxBody: 1024},
		{name: "body too large", mutate: func(r *Request) { r.Body = make([]byte, 5) }, maxBody: 4},
	} {
		request := testRequest()
		tc.mutate(&request)
		err := request.validate(tc.maxBody)
		if !errors.Is(err, ErrInvalidRequest) {
			t.Errorf("%s: error = %v, want ErrInvalidRequest", tc.name, err)
		}
	}
}

func TestRequestValidationRejectsNilBodyOnlyBySize(t *testing.T) {
	request := testRequest()
	request.Body = nil
	if err := request.validate(0); err != nil {
		t.Fatalf("empty body rejected: %v", err)
	}
}
