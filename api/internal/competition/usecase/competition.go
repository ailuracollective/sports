// Package usecase implements competition operations.
package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	competitiondomain "github.com/ailuracollective/sports/api/internal/competition/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/query"
	rulesetdomain "github.com/ailuracollective/sports/api/internal/ruleset/domain"
)

// CreateCompetition creates a competition pinned to a modality and published ruleset revision.
type CreateCompetition struct {
	competitions  CompetitionRepository
	championships ChampionshipRepository
	modalities    ModalityCatalog
	rulesets      RulesetVersionCatalog
	now           func() time.Time
}

// NewCreateCompetition wires the use case.
func NewCreateCompetition(competitions CompetitionRepository, championships ChampionshipRepository, modalities ModalityCatalog, rulesets RulesetVersionCatalog) *CreateCompetition {
	return &CreateCompetition{competitions: competitions, championships: championships, modalities: modalities, rulesets: rulesets, now: time.Now}
}

// Execute validates references and stores a new competition.
func (c *CreateCompetition) Execute(ctx context.Context, clientID, championshipID, modalityID, rulesetVersionID, name, policy string) (competitiondomain.Competition, error) {
	championshipID = competitiondomain.NormalizeText(championshipID)
	modalityID = competitiondomain.NormalizeText(modalityID)
	rulesetVersionID = competitiondomain.NormalizeText(rulesetVersionID)
	name = competitiondomain.NormalizeText(name)
	policy, perr := competitiondomain.ValidateCompetitionPolicy(policy)
	if perr != nil {
		return competitiondomain.Competition{}, perr
	}
	if err := competitiondomain.ValidateCompetition(name, policy); err != nil {
		// ValidateCompetition already validated policy; ignore duplicate
		_ = err
	}
	// validate championship exists
	if _, err := c.championships.ByID(ctx, championshipID); err != nil {
		return competitiondomain.Competition{}, err
	}
	ok, err := c.modalities.Exists(ctx, modalityID)
	if err != nil {
		return competitiondomain.Competition{}, err
	}
	if !ok {
		return competitiondomain.Competition{}, apperr.ErrNotFound
	}
	state, rvModalityID, err := c.rulesets.Version(ctx, rulesetVersionID)
	if err != nil {
		return competitiondomain.Competition{}, err
	}
	if state != rulesetdomain.StatePublished {
		return competitiondomain.Competition{}, apperr.Validation(apperr.FieldError{Field: "ruleset_version", Detail: "must be a published revision"})
	}
	if rvModalityID != modalityID {
		return competitiondomain.Competition{}, apperr.Validation(apperr.FieldError{Field: "ruleset_version", Detail: "must belong to the selected modality"})
	}
	if err := competitiondomain.ValidateCompetition(name, policy); err != nil {
		return competitiondomain.Competition{}, err
	}
	if clientID == "" {
		clientID = uuid.NewString()
	}
	now := c.now().UTC()
	competition := competitiondomain.Competition{
		ID:               clientID,
		ChampionshipID:   championshipID,
		ModalityID:       modalityID,
		RulesetVersionID: rulesetVersionID,
		Name:             name,
		Policy:           policy,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := c.competitions.Create(ctx, competition); err != nil {
		return competitiondomain.Competition{}, err
	}
	return competition, nil
}

// ListCompetitions loads competitions of a championship.
type ListCompetitions struct {
	competitions CompetitionRepository
}

// NewListCompetitions wires the use case.
func NewListCompetitions(competitions CompetitionRepository) *ListCompetitions {
	return &ListCompetitions{competitions: competitions}
}

// Execute returns one page of competitions.
func (l *ListCompetitions) Execute(ctx context.Context, championshipID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]competitiondomain.Competition, int, error) {
	return l.competitions.List(ctx, championshipID, page, sorts, filters)
}

// GetCompetition loads one competition.
type GetCompetition struct {
	competitions CompetitionRepository
}

// NewGetCompetition wires the use case.
func NewGetCompetition(competitions CompetitionRepository) *GetCompetition {
	return &GetCompetition{competitions: competitions}
}

// Execute returns the competition with the given id.
func (g *GetCompetition) Execute(ctx context.Context, id string) (competitiondomain.Competition, error) {
	return g.competitions.ByID(ctx, id)
}

// UpdateCompetition changes competition metadata.
type UpdateCompetition struct {
	competitions CompetitionRepository
	now          func() time.Time
}

// NewUpdateCompetition wires the use case.
func NewUpdateCompetition(competitions CompetitionRepository) *UpdateCompetition {
	return &UpdateCompetition{competitions: competitions, now: time.Now}
}

// Execute validates and updates a competition.
func (u *UpdateCompetition) Execute(ctx context.Context, id, name, policy string) (competitiondomain.Competition, error) {
	current, err := u.competitions.ByID(ctx, id)
	if err != nil {
		return competitiondomain.Competition{}, err
	}
	name = competitiondomain.NormalizeText(name)
	if name == "" {
		name = current.Name
	}
	if strings.TrimSpace(policy) == "" {
		policy = current.Policy
	} else {
		validated, verr := competitiondomain.ValidateCompetitionPolicy(policy)
		if verr != nil {
			return competitiondomain.Competition{}, verr
		}
		policy = validated
	}
	if err := competitiondomain.ValidateCompetition(name, policy); err != nil {
		return competitiondomain.Competition{}, err
	}
	return u.competitions.Update(ctx, id, name, policy, u.now().UTC())
}
