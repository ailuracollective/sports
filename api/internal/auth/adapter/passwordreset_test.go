package adapter

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

func newTestPasswordResetRepository(t *testing.T) (*PasswordResetRepository, func(time.Time)) {
	t.Helper()
	repo := NewPasswordResetRepository(newTestDB(t))
	now := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	repo.now = func() time.Time { return now }
	return repo, func(next time.Time) { now = next }
}

func TestPasswordResetRepositoryConsumesTokenOnce(t *testing.T) {
	repo, _ := newTestPasswordResetRepository(t)
	ctx := context.Background()
	expiresAt := time.Date(2026, 2, 1, 10, 30, 0, 0, time.UTC)

	if err := repo.Create(ctx, "user-1", "token-1", expiresAt); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	userID, err := repo.Consume(ctx, "token-1")
	if err != nil {
		t.Fatalf("Consume() error = %v", err)
	}
	if userID != "user-1" {
		t.Errorf("userID = %q, want user-1", userID)
	}

	if _, err := repo.Consume(ctx, "token-1"); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("second Consume() error = %v, want apperr.ErrNotFound", err)
	}
}

func TestPasswordResetRepositoryStoresOnlyTheHash(t *testing.T) {
	repo, _ := newTestPasswordResetRepository(t)
	if err := repo.Create(context.Background(), "user-1", "token-1", time.Date(2026, 2, 1, 10, 30, 0, 0, time.UTC)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	var model passwordResetTokenModel
	if err := repo.db.NewSelect().Model(&model).Where("prt.user_id = ?", "user-1").Scan(context.Background()); err != nil {
		t.Fatalf("select token: %v", err)
	}
	if model.TokenHash == "token-1" {
		t.Fatal("the raw token was stored")
	}
	if got, want := model.TokenHash, hashToken("token-1"); got != want {
		t.Errorf("TokenHash = %q, want %q", got, want)
	}
	if model.UsedAt != nil {
		t.Errorf("UsedAt = %v, want nil before use", model.UsedAt)
	}
}

func TestPasswordResetRepositoryRejectsExpiredToken(t *testing.T) {
	repo, setNow := newTestPasswordResetRepository(t)
	ctx := context.Background()
	if err := repo.Create(ctx, "user-1", "token-1", time.Date(2026, 2, 1, 10, 30, 0, 0, time.UTC)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	setNow(time.Date(2026, 2, 1, 10, 30, 0, 0, time.UTC))
	if _, err := repo.Consume(ctx, "token-1"); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("Consume() error = %v, want apperr.ErrNotFound", err)
	}
}

func TestPasswordResetRepositoryInvalidatesPreviousTokens(t *testing.T) {
	repo, _ := newTestPasswordResetRepository(t)
	ctx := context.Background()
	if err := repo.Create(ctx, "user-1", "old-token", time.Date(2026, 2, 1, 10, 30, 0, 0, time.UTC)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := repo.Create(ctx, "user-1", "new-token", time.Date(2026, 2, 1, 10, 30, 0, 0, time.UTC)); err != nil {
		t.Fatalf("second Create() error = %v", err)
	}

	if _, err := repo.Consume(ctx, "old-token"); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("Consume(old) error = %v, want apperr.ErrNotFound", err)
	}
	if _, err := repo.Consume(ctx, "new-token"); err != nil {
		t.Fatalf("Consume(new) error = %v", err)
	}
}

func TestPasswordResetRepositoryRejectsUnknownToken(t *testing.T) {
	repo, _ := newTestPasswordResetRepository(t)

	if _, err := repo.Consume(context.Background(), "nope"); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("Consume() error = %v, want apperr.ErrNotFound", err)
	}
}
