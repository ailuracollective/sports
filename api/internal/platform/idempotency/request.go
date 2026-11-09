package idempotency

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash"
	"strings"

	"github.com/ailuracollective/sports/api/internal/platform/cache"
)

// Limits on the client-controlled parts of a request. They keep hashing and
// logging bounded and reject values that could not be a meaningful idempotency
// identity.
const (
	// MaxKeyLength bounds the client-provided idempotency key in bytes.
	MaxKeyLength = 255
	// MaxActorLength bounds the actor identity in bytes.
	MaxActorLength = 256
	// MaxRouteLength bounds the canonical route pattern in bytes.
	MaxRouteLength = 512
	// maxMethodLength bounds the HTTP method in bytes.
	maxMethodLength = 16
)

// Version tags keep the digests stable and distinguishable if their inputs ever
// change. Changing either value invalidates every stored record.
const (
	fingerprintDomain = "idempotency-fingerprint-v1"
	storageKeyDomain  = "idempotency-key-v1"
	storageKeyPrefix  = "v1-"
)

// Request is the HTTP-neutral identity of one idempotent request.
//
// Scope, Actor and Key are the request scope: together they select the stored
// reservation, so the same client key used on another endpoint or by another
// actor is an independent request. Method, Route and Body are the request
// content: together they produce the fingerprint that distinguishes equivalent
// requests from a reused key.
type Request struct {
	// Scope names the protected endpoint, for example "teams.create". It must
	// be a valid cache namespace: lowercase, at most 64 bytes, starting with a
	// letter or digit.
	Scope string
	// Actor is the authenticated principal that owns the key. Anonymous
	// requests have no stable actor and must not opt in.
	Actor string
	// Key is the idempotency key the client sent. It is never persisted or
	// logged; the store receives its scoped digest instead.
	Key string
	// Method is the HTTP method, in uppercase.
	Method string
	// Route is the canonical route pattern, for example "/api/teams/:id",
	// never the concrete path. Two paths that match the same route must
	// produce the same value or they will be fingerprinted differently.
	Route string
	// Body is the raw request body. Equivalent requests must send it byte for
	// byte; the fingerprint covers the exact bytes.
	Body []byte
}

// validate checks every field before the request reaches the store. maxBody
// bounds the body in bytes; the service passes its configured limit.
func (r Request) validate(maxBody int) error {
	if err := cache.ValidateNamespace(r.Scope); err != nil {
		return fmt.Errorf("%w: scope: %w", ErrInvalidRequest, err)
	}
	if err := validateActor(r.Actor); err != nil {
		return err
	}
	if err := validateKey(r.Key); err != nil {
		return err
	}
	if err := validateMethod(r.Method); err != nil {
		return err
	}
	if err := validateRoute(r.Route); err != nil {
		return err
	}
	if len(r.Body) > maxBody {
		return fmt.Errorf("%w: body is %d bytes, above the %d byte limit", ErrInvalidRequest, len(r.Body), maxBody)
	}
	return nil
}

func validateActor(actor string) error {
	return validateVisibleASCII("actor", actor, MaxActorLength)
}

func validateKey(key string) error {
	return validateVisibleASCII("key", key, MaxKeyLength)
}

// ValidateKey reports whether key is acceptable as a client idempotency key:
// non-empty, at most MaxKeyLength bytes and printable ASCII without spaces. The
// HTTP layer validates the header before reading the body; Request.validate
// repeats the check before the store is touched.
func ValidateKey(key string) error {
	return validateKey(key)
}

// validateVisibleASCII rejects empty, oversized and non-printable values. The
// request identity fields are compared and hashed, so whitespace and control
// characters would make equivalent-looking requests disagree.
func validateVisibleASCII(field, value string, limit int) error {
	switch {
	case value == "":
		return fmt.Errorf("%w: %s is required", ErrInvalidRequest, field)
	case len(value) > limit:
		return fmt.Errorf("%w: %s is longer than %d bytes", ErrInvalidRequest, field, limit)
	}
	for i := 0; i < len(value); i++ {
		if value[i] < 0x21 || value[i] > 0x7e {
			return fmt.Errorf("%w: %s must contain only printable ASCII without spaces", ErrInvalidRequest, field)
		}
	}
	return nil
}

func validateMethod(method string) error {
	switch {
	case method == "":
		return fmt.Errorf("%w: method is required", ErrInvalidRequest)
	case len(method) > maxMethodLength:
		return fmt.Errorf("%w: method is longer than %d bytes", ErrInvalidRequest, maxMethodLength)
	}
	for i := 0; i < len(method); i++ {
		if method[i] < 'A' || method[i] > 'Z' {
			return fmt.Errorf("%w: method must be uppercase ASCII letters", ErrInvalidRequest)
		}
	}
	return nil
}

func validateRoute(route string) error {
	if route != "" && !strings.HasPrefix(route, "/") {
		return fmt.Errorf("%w: route must start with /", ErrInvalidRequest)
	}
	return validateVisibleASCII("route", route, MaxRouteLength)
}

// fingerprint returns the deterministic digest of the request content. Actor
// and scope are deliberately excluded: they select the reservation through
// storageKey, so the same content under a different actor never shares a
// fingerprint comparison.
func (r Request) fingerprint() string {
	body := sha256.Sum256(r.Body)
	digest := sha256.New()
	writeString(digest, fingerprintDomain)
	writeString(digest, strings.ToUpper(r.Method))
	writeString(digest, r.Route)
	writeBytes(digest, body[:])
	return hex.EncodeToString(digest.Sum(nil))
}

// storageKey returns the key the reservation store sees. Hashing the scope,
// actor and client key keeps the raw idempotency key out of storage and logs
// and gives every combination a fixed-length key.
func (r Request) storageKey() string {
	digest := sha256.New()
	writeString(digest, storageKeyDomain)
	writeString(digest, r.Scope)
	writeString(digest, r.Actor)
	writeString(digest, r.Key)
	return storageKeyPrefix + hex.EncodeToString(digest.Sum(nil))
}

// writeString writes an unambiguous, length-prefixed field. Without the prefix,
// moving bytes from one field to the next could produce the same digest.
func writeString(digest hash.Hash, value string) {
	writeBytes(digest, []byte(value))
}

func writeBytes(digest hash.Hash, value []byte) {
	var size [8]byte
	binary.BigEndian.PutUint64(size[:], uint64(len(value)))
	digest.Write(size[:])
	digest.Write(value)
}
