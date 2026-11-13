// Package usecase implements the season, championship and competition
// operations.
package usecase

import (
	"context"
	"time"

	"github.com/ailuracollective/sports/api/internal/competition/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// SeasonRepository is the port for season persistence.
type SeasonRepository interface {
	Create(ctx context.Context, season domain.Season) error
	ByID(ctx context.Context, id string) (domain.Season, error)
	List(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Season, int, error)
	Update(ctx context.Context, id, name, ageReferenceDate, startDate, endDate string, juvenileMaxAge *int, at time.Time) (domain.Season, error)
}

// ChampionshipRepository is the port for championship persistence.
type ChampionshipRepository interface {
	Create(ctx context.Context, championship domain.Championship) error
	ByID(ctx context.Context, id string) (domain.Championship, error)
	List(ctx context.Context, seasonID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Championship, int, error)
	Update(ctx context.Context, id, name string, at time.Time) (domain.Championship, error)
}

// CompetitionRepository is the port for competition persistence.
type CompetitionRepository interface {
	Create(ctx context.Context, competition domain.Competition) error
	ByID(ctx context.Context, id string) (domain.Competition, error)
	List(ctx context.Context, championshipID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Competition, int, error)
	Update(ctx context.Context, id, name, policy string, at time.Time) (domain.Competition, error)
}

// SeasonCatalog validates season references.
type SeasonCatalog interface {
	Exists(ctx context.Context, id string) (bool, error)
}

// ModalityCatalog validates modality references.
type ModalityCatalog interface {
	Exists(ctx context.Context, id string) (bool, error)
}

// RulesetVersionCatalog validates pinned ruleset revisions.
type RulesetVersionCatalog interface {
	Version(ctx context.Context, id string) (state string, modalityID string, err error)
}
