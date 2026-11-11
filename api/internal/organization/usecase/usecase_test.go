package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/organization/domain"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

type fakeNeighborhoodRepository struct {
	byID domain.Neighborhood
	err  error
}

func (f *fakeNeighborhoodRepository) Create(_ context.Context, _ domain.Neighborhood) error {
	return nil
}
func (f *fakeNeighborhoodRepository) ByID(_ context.Context, _ string) (domain.Neighborhood, error) {
	return f.byID, f.err
}
func (f *fakeNeighborhoodRepository) List(_ context.Context, _ query.Page, _ []query.Sort, _ []query.Filter) ([]domain.Neighborhood, int, error) {
	return nil, 0, nil
}
func (f *fakeNeighborhoodRepository) Update(_ context.Context, _, _, _ string, _ time.Time) (domain.Neighborhood, error) {
	return domain.Neighborhood{}, nil
}

type fakeInstitutionRepository struct {
	created   domain.Institution
	createErr error
}

func (f *fakeInstitutionRepository) Create(_ context.Context, institution domain.Institution) error {
	f.created = institution
	return f.createErr
}
func (f *fakeInstitutionRepository) ByID(_ context.Context, _ string) (domain.Institution, error) {
	return domain.Institution{}, nil
}
func (f *fakeInstitutionRepository) List(_ context.Context, _ query.Page, _ []query.Sort, _ []query.Filter) ([]domain.Institution, int, error) {
	return nil, 0, nil
}
func (f *fakeInstitutionRepository) Update(_ context.Context, _, _, _, _ string, _ time.Time) (domain.Institution, error) {
	return domain.Institution{}, nil
}
func (f *fakeInstitutionRepository) Deactivate(_ context.Context, _ string, _ time.Time) (domain.Institution, error) {
	return domain.Institution{}, nil
}
func (f *fakeInstitutionRepository) Reactivate(_ context.Context, _ string, _ time.Time) (domain.Institution, error) {
	return domain.Institution{}, nil
}

func TestCreateInstitution(t *testing.T) {
	now := time.Now().UTC()
	neighborhoods := &fakeNeighborhoodRepository{byID: domain.Neighborhood{ID: "n-1", Name: "Centro"}}
	institutions := &fakeInstitutionRepository{}
	uc := NewCreateInstitution(institutions, neighborhoods)
	got, err := uc.Execute(context.Background(), "", "Club", "A club", "n-1")
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if got.Name != "Club" || got.NeighborhoodID != "n-1" {
		t.Fatalf("unexpected institution: %+v", got)
	}
	if institutions.created.Name != "Club" {
		t.Fatalf("not stored: %+v", institutions.created)
	}
	_ = now
}
