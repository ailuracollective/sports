package adapter

import (
	"time"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/auth/usecase"
	"github.com/ailuracollective/sports/api/internal/platform/mapping"
)

func toUserModel(user domain.User) userModel {
	return userModel{
		ID:           user.ID,
		Email:        user.Email,
		Name:         user.Name,
		PasswordHash: user.PasswordHash,
		Role:         string(user.Role),
		TokenVersion: user.TokenVersion,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
	}
}

func toUserDomain(model userModel) domain.User {
	return domain.User{
		ID:           model.ID,
		Email:        model.Email,
		Name:         model.Name,
		PasswordHash: model.PasswordHash,
		Role:         domain.Role(model.Role),
		TokenVersion: model.TokenVersion,
		CreatedAt:    model.CreatedAt,
		UpdatedAt:    model.UpdatedAt,
	}
}

func toUserResource(user domain.User) *userResource {
	return &userResource{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		Role:      string(user.Role),
		CreatedAt: mapping.TimeRFC3339(user.CreatedAt),
		UpdatedAt: mapping.TimeRFC3339(user.UpdatedAt),
	}
}

// toUserResources maps a list of accounts to their JSON:API representation.
func toUserResources(users []domain.User) []*userResource {
	resources := make([]*userResource, 0, len(users))
	for _, user := range users {
		resources = append(resources, toUserResource(user))
	}
	return resources
}

func toTokenResource(pair usecase.TokenPair) *tokenResource {
	return &tokenResource{
		ID:               pair.Access.ID,
		AccessToken:      pair.Access.Value,
		TokenType:        "Bearer",
		ExpiresIn:        int(pair.Access.ExpiresIn / time.Second),
		ExpiresAt:        mapping.TimeRFC3339(pair.Access.ExpiresAt),
		RefreshToken:     pair.Session.RefreshToken,
		RefreshExpiresIn: int(pair.Session.RefreshExpiresIn / time.Second),
		RefreshExpiresAt: mapping.TimeRFC3339(pair.Session.RefreshExpiresAt),
	}
}
