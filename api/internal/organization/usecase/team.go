package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/organization/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// CreateTeam creates a team owned by an existing institution.
type CreateTeam struct {
	institutions InstitutionRepository
	teams        TeamRepository
	now          func() time.Time
}

// NewCreateTeam wires the create-team use case.
func NewCreateTeam(institutions InstitutionRepository, teams TeamRepository) *CreateTeam {
	return &CreateTeam{institutions: institutions, teams: teams, now: time.Now}
}

// Execute validates and stores a new team. The institution is required and
// must be active. A duplicate team name within the institution is
// apperr.ErrConflict.
func (c *CreateTeam) Execute(ctx context.Context, institutionID, clientID, name, description string) (domain.Team, error) {
	institutionID = domain.NormalizeText(institutionID)
	name = domain.NormalizeText(name)
	description = domain.NormalizeText(description)
	if err := domain.ValidateTeamDefinition(institutionID, name, description); err != nil {
		return domain.Team{}, err
	}
	if err := activeInstitution(ctx, c.institutions, institutionID); err != nil {
		return domain.Team{}, err
	}

	if clientID == "" {
		clientID = uuid.NewString()
	}
	now := c.now().UTC()
	team := domain.Team{
		ID:            clientID,
		InstitutionID: institutionID,
		Name:          name,
		Description:   description,
		Active:        true,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := c.teams.Create(ctx, team); err != nil {
		return domain.Team{}, err
	}
	return team, nil
}

// ListTeams loads the teams of one institution, active or not.
type ListTeams struct {
	teams TeamRepository
}

// NewListTeams wires the list-teams use case.
func NewListTeams(teams TeamRepository) *ListTeams {
	return &ListTeams{teams: teams}
}

// Execute returns one page of the teams of the institution.
func (l *ListTeams) Execute(ctx context.Context, institutionID string, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.Team, int, error) {
	return l.teams.ListByInstitution(ctx, institutionID, page, sorts, filters)
}

// ListAllTeams loads teams across every institution.
type ListAllTeams struct {
	teams TeamSummaryRepository
}

// NewListAllTeams wires the global list use case.
func NewListAllTeams(teams TeamSummaryRepository) *ListAllTeams {
	return &ListAllTeams{teams: teams}
}

// Execute returns one page of team summaries in the requested order.
func (l *ListAllTeams) Execute(ctx context.Context, page query.Page, sorts []query.Sort, filters []query.Filter) ([]domain.TeamSummary, int, error) {
	return l.teams.ListSummaries(ctx, page, sorts, filters)
}

// GetTeam loads one team by id.
type GetTeam struct {
	teams TeamRepository
}

// NewGetTeam wires the read-team use case.
func NewGetTeam(teams TeamRepository) *GetTeam {
	return &GetTeam{teams: teams}
}

// Execute returns the team with the given id, or apperr.ErrNotFound.
func (g *GetTeam) Execute(ctx context.Context, id string) (domain.Team, error) {
	return g.teams.ByID(ctx, id)
}

// UpdateTeam changes the display metadata of a team. The owning institution
// never changes.
type UpdateTeam struct {
	teams TeamRepository
	now   func() time.Time
}

// NewUpdateTeam wires the update-team use case.
func NewUpdateTeam(teams TeamRepository) *UpdateTeam {
	return &UpdateTeam{teams: teams, now: time.Now}
}

// Execute validates the new metadata against the stored row and returns it.
func (u *UpdateTeam) Execute(ctx context.Context, id, name, description string) (domain.Team, error) {
	current, err := u.teams.ByID(ctx, id)
	if err != nil {
		return domain.Team{}, err
	}
	name = domain.NormalizeText(name)
	description = domain.NormalizeText(description)
	if name == "" {
		name = current.Name
	}
	if description == "" {
		description = current.Description
	}
	if err := domain.ValidateTeamDefinition(current.InstitutionID, name, description); err != nil {
		return domain.Team{}, err
	}
	return u.teams.Update(ctx, id, name, description, u.now().UTC())
}

// DeactivateTeam retires a team without deleting it, so references keep
// resolving.
type DeactivateTeam struct {
	teams TeamRepository
	now   func() time.Time
}

// NewDeactivateTeam wires the deactivate-team use case.
func NewDeactivateTeam(teams TeamRepository) *DeactivateTeam {
	return &DeactivateTeam{teams: teams, now: time.Now}
}

// Execute marks the team inactive. It returns apperr.ErrNotFound for an
// unknown id and the stored row when the team is already inactive.
func (d *DeactivateTeam) Execute(ctx context.Context, id string) (domain.Team, error) {
	return d.teams.Deactivate(ctx, id, d.now().UTC())
}

// activeInstitution checks that the institution exists and is not retired.
func activeInstitution(ctx context.Context, institutions InstitutionRepository, id string) error {
	institution, err := institutions.ByID(ctx, id)
	if err != nil {
		return err
	}
	if !institution.Active {
		return fmt.Errorf("institution is inactive: %w", apperr.ErrConflict)
	}
	return nil
}

// SetCrest records a confirmed crest upload for a team.
type SetCrest struct {
	teams TeamRepository
	now   func() time.Time
}

// NewSetCrest wires the crest confirmation use case.
func NewSetCrest(teams TeamRepository) *SetCrest {
	return &SetCrest{teams: teams, now: time.Now}
}

// Execute stores the crest version timestamp and returns the stored team.
func (s *SetCrest) Execute(ctx context.Context, id string) (domain.Team, error) {
	return s.teams.SetCrest(ctx, id, s.now().UTC())
}
