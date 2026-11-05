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
	users  UserRepository
	roles  RoleRepository
	access UserAccessRepository
}

// NewPromoteAdmins wires the startup promotion.
func NewPromoteAdmins(users UserRepository, roles RoleRepository, access UserAccessRepository) *PromoteAdmins {
	return &PromoteAdmins{users: users, roles: roles, access: access}
}

// Execute grants the admin role to the account behind each address and returns
// the addresses that matched no account. It is idempotent: promoting an admin
// again is a no-op. A missing admin role or database failure stops startup.
func (p *PromoteAdmins) Execute(ctx context.Context, emails []string) ([]string, error) {
	admin, err := p.roles.ByName(ctx, domain.RoleAdminName)
	if err != nil {
		return nil, fmt.Errorf("find admin role: %w", err)
	}

	var missing []string
	for _, email := range emails {
		email = domain.NormalizeEmail(email)
		user, err := p.users.ByEmail(ctx, email)
		switch {
		case errors.Is(err, apperr.ErrNotFound):
			missing = append(missing, email)
			continue
		case err != nil:
			return missing, fmt.Errorf("find admin account %q: %w", email, err)
		}
		if err := p.access.AddRole(ctx, user.ID, admin.ID); err != nil {
			return missing, fmt.Errorf("promote admin %q: %w", email, err)
		}
	}
	return missing, nil
}
