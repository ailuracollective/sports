package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// PromoteAdmins grants the admin role to existing accounts at startup. It never
// creates accounts: granting admin during registration would let whoever
// registers a promoted address first take it.
type PromoteAdmins struct {
	users UserRepository
}

// NewPromoteAdmins wires the startup promotion.
func NewPromoteAdmins(users UserRepository) *PromoteAdmins {
	return &PromoteAdmins{users: users}
}

// Execute promotes the account behind each address and returns the addresses
// that matched no account. It is idempotent: promoting an admin again is a
// no-op. A database failure stops the promotion and is returned; missing
// accounts are reported separately so startup can log them.
func (p *PromoteAdmins) Execute(ctx context.Context, emails []string) ([]string, error) {
	var missing []string
	for _, email := range emails {
		email = domain.NormalizeEmail(email)
		if err := p.users.SetRoleByEmail(ctx, email, domain.RoleAdmin); err != nil {
			if errors.Is(err, apperr.ErrNotFound) {
				missing = append(missing, email)
				continue
			}
			return missing, fmt.Errorf("promote admin %q: %w", email, err)
		}
	}
	return missing, nil
}
