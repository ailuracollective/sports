package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

type passwordUpdate struct {
	userID    string
	hash      string
	changedAt time.Time
}

type roleUpdate struct {
	email string
	role  domain.Role
}

type fakeUserRepository struct {
	byEmail   domain.User
	emailErr  error
	byID      domain.User
	idErr     error
	createErr error
	created   []domain.User

	users    []domain.User
	listErr  error
	role     domain.Role
	roleErr  error
	notFound map[string]bool

	roleUpdates []roleUpdate
	setRoleErr  error

	passwordUpdates []passwordUpdate
	updateErr       error
	tokenVersion    int
	tokenVersionErr error
}

func (f *fakeUserRepository) Create(_ context.Context, user domain.User) error {
	f.created = append(f.created, user)
	return f.createErr
}

func (f *fakeUserRepository) ByEmail(_ context.Context, _ string) (domain.User, error) {
	return f.byEmail, f.emailErr
}

func (f *fakeUserRepository) ByID(_ context.Context, _ string) (domain.User, error) {
	return f.byID, f.idErr
}

func (f *fakeUserRepository) List(_ context.Context) ([]domain.User, error) {
	return f.users, f.listErr
}

func (f *fakeUserRepository) Role(_ context.Context, _ string) (domain.Role, error) {
	return f.role, f.roleErr
}

func (f *fakeUserRepository) SetRoleByEmail(_ context.Context, email string, role domain.Role) error {
	f.roleUpdates = append(f.roleUpdates, roleUpdate{email: email, role: role})
	if f.notFound[email] {
		return apperr.ErrNotFound
	}
	return f.setRoleErr
}

func (f *fakeUserRepository) UpdatePassword(_ context.Context, userID, hash string, changedAt time.Time) error {
	f.passwordUpdates = append(f.passwordUpdates, passwordUpdate{userID: userID, hash: hash, changedAt: changedAt})
	return f.updateErr
}

func (f *fakeUserRepository) TokenVersion(_ context.Context, _ string) (int, error) {
	return f.tokenVersion, f.tokenVersionErr
}

// passwordCheck records one Verify call so tests can assert which hash an
// attempt was checked against.
type passwordCheck struct {
	hash     string
	password string
}

// fakePasswordHasher uses a reversible "hash:<password>" format, which is enough
// to assert the wiring without bcrypt's cost.
type fakePasswordHasher struct {
	hashErr   error
	verifyErr error
	hashed    []string
	checks    []passwordCheck
}

func (f *fakePasswordHasher) Hash(password string) (string, error) {
	f.hashed = append(f.hashed, password)
	if f.hashErr != nil {
		return "", f.hashErr
	}
	return "hash:" + password, nil
}

func (f *fakePasswordHasher) Verify(hash, password string) error {
	f.checks = append(f.checks, passwordCheck{hash: hash, password: password})
	if f.verifyErr != nil {
		return f.verifyErr
	}
	if hash != "hash:"+password {
		return errors.New("password mismatch")
	}
	return nil
}

type issuedToken struct {
	user      domain.User
	sessionID string
}

type fakeTokenIssuer struct {
	token  Token
	err    error
	issued []issuedToken
}

func (f *fakeTokenIssuer) Issue(user domain.User, sessionID string) (Token, error) {
	f.issued = append(f.issued, issuedToken{user: user, sessionID: sessionID})
	return f.token, f.err
}

type fakeSessionRepository struct {
	session      Session
	started      []string
	rotated      []string
	revoked      []string
	revokedUsers []string
	startErr     error
	rotateErr    error
	revokeErr    error
	revokeAllErr error
}

func (f *fakeSessionRepository) Start(_ context.Context, userID string) (Session, error) {
	f.started = append(f.started, userID)
	return f.session, f.startErr
}

func (f *fakeSessionRepository) Rotate(_ context.Context, refreshToken string) (Session, error) {
	f.rotated = append(f.rotated, refreshToken)
	return f.session, f.rotateErr
}

func (f *fakeSessionRepository) Revoke(_ context.Context, sessionID string) error {
	f.revoked = append(f.revoked, sessionID)
	return f.revokeErr
}

func (f *fakeSessionRepository) RevokeAllForUser(_ context.Context, userID string) error {
	f.revokedUsers = append(f.revokedUsers, userID)
	return f.revokeAllErr
}

type createdReset struct {
	userID    string
	token     string
	expiresAt time.Time
}

type fakePasswordResetRepository struct {
	created    []createdReset
	userID     string
	consumeErr error
	createErr  error
	consumed   []string
}

func (f *fakePasswordResetRepository) Create(_ context.Context, userID, token string, expiresAt time.Time) error {
	f.created = append(f.created, createdReset{userID: userID, token: token, expiresAt: expiresAt})
	return f.createErr
}

func (f *fakePasswordResetRepository) Consume(_ context.Context, token string) (string, error) {
	f.consumed = append(f.consumed, token)
	return f.userID, f.consumeErr
}

type sentReset struct {
	to        string
	name      string
	token     string
	expiresAt time.Time
}

type fakeNotifier struct {
	sent []sentReset
	err  error
}

func (f *fakeNotifier) SendPasswordReset(_ context.Context, to, name, token string, expiresAt time.Time) error {
	f.sent = append(f.sent, sentReset{to: to, name: name, token: token, expiresAt: expiresAt})
	return f.err
}
