package usecase

import (
	"context"
	"errors"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
)

type fakeUserRepository struct {
	byEmail   domain.User
	emailErr  error
	byID      domain.User
	idErr     error
	createErr error
	created   []domain.User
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

type fakeTokenIssuer struct {
	token  Token
	err    error
	issued []domain.User
}

func (f *fakeTokenIssuer) Issue(user domain.User) (Token, error) {
	f.issued = append(f.issued, user)
	return f.token, f.err
}
