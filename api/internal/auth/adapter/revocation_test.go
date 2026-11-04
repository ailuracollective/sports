package adapter

import (
	"context"
	"testing"
	"time"
)

func TestRevocationRepository(t *testing.T) {
	repo := NewRevocationRepository(newTestDB(t))
	ctx := context.Background()
	expiresAt := time.Now().Add(time.Hour).UTC()

	if err := repo.Revoke(ctx, "jti-1", "user-1", expiresAt); err != nil {
		t.Fatalf("Revoke() error = %v", err)
	}
	revoked, err := repo.IsRevoked(ctx, "jti-1")
	if err != nil {
		t.Fatalf("IsRevoked() error = %v", err)
	}
	if !revoked {
		t.Error("token is not revoked after Revoke()")
	}

	// Revoking twice is idempotent.
	if err := repo.Revoke(ctx, "jti-1", "user-1", expiresAt); err != nil {
		t.Fatalf("second Revoke() error = %v", err)
	}

	// Expired rows are pruned during Revoke.
	if err := repo.Revoke(ctx, "jti-old", "user-1", time.Now().Add(-time.Hour)); err != nil {
		t.Fatalf("Revoke() of an expired token error = %v", err)
	}
	if revoked, err := repo.IsRevoked(ctx, "jti-old"); err != nil || revoked {
		t.Errorf("expired revocation: revoked = %v, err = %v; want false, nil", revoked, err)
	}

	for _, tokenID := range []string{"missing", ""} {
		if revoked, err := repo.IsRevoked(ctx, tokenID); err != nil || revoked {
			t.Errorf("IsRevoked(%q) = (%v, %v), want (false, nil)", tokenID, revoked, err)
		}
	}
}
