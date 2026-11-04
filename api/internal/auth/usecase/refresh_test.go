package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
)

func TestRefreshRotatesTheSessionAndIssuesAToken(t *testing.T) {
	sessions := &fakeSessionRepository{session: Session{
		ID: "session-1", UserID: "user-1", RefreshToken: "new-refresh",
	}}
	want := Token{ID: "access-2", Value: "signed-2"}
	tokens := &fakeTokenIssuer{token: want}
	refresh := NewRefresh(sessions, tokens)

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
}

func TestRefreshRejectsAnEmptyToken(t *testing.T) {
	sessions := &fakeSessionRepository{}
	refresh := NewRefresh(sessions, &fakeTokenIssuer{})

	if _, err := refresh.Execute(context.Background(), ""); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("Execute() error = %v, want domain.ErrInvalidRefreshToken", err)
	}
	if len(sessions.rotated) != 0 {
		t.Error("an empty refresh token reached the repository")
	}
}

func TestRefreshPropagatesRotationFailure(t *testing.T) {
	sessions := &fakeSessionRepository{rotateErr: domain.ErrInvalidRefreshToken}
	refresh := NewRefresh(sessions, &fakeTokenIssuer{})

	if _, err := refresh.Execute(context.Background(), "replayed"); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("Execute() error = %v, want domain.ErrInvalidRefreshToken", err)
	}
}

func TestRefreshPropagatesTokenIssuingFailure(t *testing.T) {
	failure := errors.New("cannot sign")
	sessions := &fakeSessionRepository{session: Session{ID: "session-1", UserID: "user-1"}}
	refresh := NewRefresh(sessions, &fakeTokenIssuer{err: failure})

	if _, err := refresh.Execute(context.Background(), "refresh"); !errors.Is(err, failure) {
		t.Fatalf("Execute() error = %v, want the signing failure", err)
	}
}
