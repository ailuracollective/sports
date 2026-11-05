package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
)

// Register creates accounts.
type Register struct {
	users  UserRepository
	hasher PasswordHasher
	now    func() time.Time
}

// NewRegister wires the create-account use case.
func NewRegister(users UserRepository, hasher PasswordHasher) *Register {
	return &Register{users: users, hasher: hasher, now: time.Now}
}

// Execute validates and stores a new account. When id is empty it generates a
// UUID; otherwise it uses the client-provided id, which the handler has already
// validated as a UUID. It returns a validation error for invalid fields and
// apperr.ErrConflict when the email is already registered.
func (r *Register) Execute(ctx context.Context, id, email, name, password string) (domain.User, error) {
	email = domain.NormalizeEmail(email)
	name = domain.NormalizeName(name)
	if err := domain.ValidateRegistration(email, name, password); err != nil {
		return domain.User{}, err
	}

	hash, err := r.hasher.Hash(password)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash password: %w", err)
	}

	if id == "" {
		id = uuid.NewString()
	}
	now := r.now().UTC()
	user := domain.User{
		ID:           id,
		Email:        email,
		Name:         name,
		PasswordHash: hash,
		Role:         domain.DefaultRole,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := r.users.Create(ctx, user); err != nil {
		return domain.User{}, err
	}
	return user, nil
}
