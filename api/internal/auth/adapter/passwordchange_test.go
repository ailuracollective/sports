package adapter

import (
	"context"
	"testing"
	"time"

	"github.com/uptrace/bun"
	"golang.org/x/crypto/bcrypt"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
)

func newChangeRepo(t *testing.T) (*PasswordChangeRepository, *UserRepository, *SessionRepository, *bun.DB) {
	t.Helper()
	db := newTestDB(t)
	users := NewUserRepository(db)
	sessions := NewSessionRepository(db, time.Hour)
	return NewPasswordChangeRepository(db, users, sessions), users, sessions, db
}

func newLiveSession(t *testing.T, sessions *SessionRepository, userID string) {
	t.Helper()
	if _, err := sessions.Start(context.Background(), userID); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
}

func liveRefreshTokens(t *testing.T, db *bun.DB, ctx context.Context, userID string) int {
	t.Helper()
	var live int
	if err := db.NewSelect().
		Model((*refreshTokenModel)(nil)).
		ColumnExpr("count(*)").
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Scan(ctx, &live); err != nil {
		t.Fatalf("count live refresh tokens: %v", err)
	}
	return live
}

// TestChangePasswordAppliesTheHashAndRevokesSessionsTogether covers the atomic
// behavior: a change writes the hash and ends every live session.
func TestChangePasswordAppliesTheHashAndRevokesSessionsTogether(t *testing.T) {
	repo, users, sessions, db := newChangeRepo(t)
	ctx := context.Background()

	if err := users.Create(ctx, domainUser("user-1", "hash")); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	newLiveSession(t, sessions, "user-1")

	if err := repo.Change(ctx, "user-1", "new-hash", time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("Change() error = %v", err)
	}
	if got, err := users.TokenVersion(ctx, "user-1"); err != nil || got != 1 {
		t.Errorf("TokenVersion() = %d, %v; want 1", got, err)
	}
	if got := liveRefreshTokens(t, db, ctx, "user-1"); got != 0 {
		t.Errorf("live refresh tokens = %d, want 0", got)
	}
}

// TestChangePasswordRollsTheRevocationBack proves atomicity: a hash write that
// fails inside the transaction must not leave revoked sessions behind.
func TestChangePasswordRollsTheRevocationBack(t *testing.T) {
	repo, users, sessions, db := newChangeRepo(t)
	ctx := context.Background()

	if err := users.Create(ctx, domainUser("user-1", "hash")); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	newLiveSession(t, sessions, "user-1")
	if _, err := db.ExecContext(ctx, "CREATE TRIGGER fail_users_update BEFORE UPDATE ON users BEGIN SELECT RAISE(FAIL, 'intentional'); END"); err != nil {
		t.Fatalf("create trigger: %v", err)
	}
	defer func() {
		if _, err := db.ExecContext(ctx, "DROP TRIGGER fail_users_update"); err != nil {
			t.Fatalf("drop trigger: %v", err)
		}
	}()

	if err := repo.Change(ctx, "user-1", "new-hash", time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)); err == nil {
		t.Fatal("Change() error = nil, want the intentional update failure")
	}
	if got := liveRefreshTokens(t, db, ctx, "user-1"); got != 1 {
		t.Errorf("live refresh tokens = %d, want 1: the revocation must roll back", got)
	}
}

// domainUser returns an account with a cheap bcrypt hash so tests stay fast.
func domainUser(id, password string) (result domain.User) {
	hash, err := NewBcryptHasher(bcrypt.MinCost).Hash(password)
	if err != nil {
		panic(err)
	}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	result = domain.User{
		ID:           id,
		Email:        id + "@example.com",
		Name:         id,
		PasswordHash: hash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	return result
}
