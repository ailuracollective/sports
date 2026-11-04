package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

func TestRefreshRotatesTheSessionAndIssuesAToken(t *testing.T) {
	sessions := &fakeSessionRepository{session: Session{
		ID: "session-1", UserID: "user-1", RefreshToken: "new-refresh",
	}}
	users := &fakeUserRepository{byID: domain.User{ID: "user-1", TokenVersion: 3}}
	want := Token{ID: "access-2", Value: "signed-2"}
	tokens := &fakeTokenIssuer{token: want}
	refresh := NewRefresh(sessions, tokens, users)

	pair, err := refresh.Execute(context.Background(), "old-refresh")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if pair.Access != want || pair.Session.RefreshToken != "new-refresh" {
		t.Errorf("pair = %+v, want the rotated session and new access token", pair)
	}
	if len(sessions.rotated) != 1 || sessions.rotated[0] != "old-refresh" {
		t.Errorf("rotated = %v, want [old-refresh]", sessions.rotated)
	}
	if len(tokens.issued) != 1 || tokens.issued[0].sessionID != "session-1" || tokens.issued[0].user.ID != "user-1" {
		t.Fatalf("issued = %+v, want user-1 in session-1", tokens.issued)
	}
	if got, want := tokens.issued[0].user.TokenVersion, 3; got != want {
		t.Errorf("issued token version = %d, want the account version %d", got, want)
	}
}

func TestRefreshRejectsAnEmptyToken(t *testing.T) {
	sessions := &fakeSessionRepository{}
	refresh := NewRefresh(sessions, &fakeTokenIssuer{}, &fakeUserRepository{})

	if _, err := refresh.Execute(context.Background(), ""); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("Execute() error = %v, want domain.ErrInvalidRefreshToken", err)
	}
	if len(sessions.rotated) != 0 {
		t.Error("an empty refresh token reached the repository")
	}
}

func TestRefreshPropagatesRotationFailure(t *testing.T) {
	sessions := &fakeSessionRepository{rotateErr: domain.ErrInvalidRefreshToken}
	refresh := NewRefresh(sessions, &fakeTokenIssuer{}, &fakeUserRepository{})

	if _, err := refresh.Execute(context.Background(), "replayed"); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("Execute() error = %v, want domain.ErrInvalidRefreshToken", err)
	}
}

func TestRefreshRejectsADeletedAccount(t *testing.T) {
	sessions := &fakeSessionRepository{session: Session{ID: "session-1", UserID: "user-1"}}
	users := &fakeUserRepository{idErr: apperr.ErrNotFound}
	refresh := NewRefresh(sessions, &fakeTokenIssuer{}, users)

	if _, err := refresh.Execute(context.Background(), "refresh"); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("Execute() error = %v, want domain.ErrInvalidRefreshToken", err)
	}
}

func TestRefreshPropagatesTokenIssuingFailure(t *testing.T) {
	failure := errors.New("cannot sign")
	sessions := &fakeSessionRepository{session: Session{ID: "session-1", UserID: "user-1"}}
	users := &fakeUserRepository{byID: domain.User{ID: "user-1"}}
	refresh := NewRefresh(sessions, &fakeTokenIssuer{err: failure}, users)

	if _, err := refresh.Execute(context.Background(), "refresh"); !errors.Is(err, failure) {
		t.Fatalf("Execute() error = %v, want the signing failure", err)
	}
}
