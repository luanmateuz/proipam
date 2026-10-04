package organization

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain"
	"github.com/luanmateuz/proipam/internal/ports"
)

type ListOrganizationInput struct {
	ActiveOnly bool
}

type ListOrganizationOutput struct {
	Organizations []*domain.Organization
	Total         int
}

type ListOrganizationUseCase struct {
	orgRepository ports.OrganizationRepository
}

func NewListOrganizationUseCase(orgRepository ports.OrganizationRepository) *ListOrganizationUseCase {
	return &ListOrganizationUseCase{
		orgRepository: orgRepository,
	}
}

func (uc *ListOrganizationUseCase) Execute(ctx context.Context, input ListOrganizationInput) (*ListOrganizationOutput, error) {
	var organizations []*domain.Organization
	var err error

	if input.ActiveOnly {
		organizations, err = uc.orgRepository.FindAllActive(ctx)
	} else {
		organizations, err = uc.orgRepository.FindAll(ctx)
	}

	if err != nil {
		return nil, err
	}

	return &ListOrganizationOutput{
		Organizations: organizations,
		Total:         len(organizations),
	}, nil
}
