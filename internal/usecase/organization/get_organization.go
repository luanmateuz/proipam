package organization

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
)

type GetOrganizationInput struct {
	ID int
}

type GetOrganizationOutput struct {
	Organization *entity.Organization
}

type GetOrganizationUseCase struct {
	orgRepository ports.OrganizationRepository
}

func NewGetOrganizationUseCase(orgRepository ports.OrganizationRepository) *GetOrganizationUseCase {
	return &GetOrganizationUseCase{
		orgRepository: orgRepository,
	}
}

func (uc *GetOrganizationUseCase) Execute(ctx context.Context, input GetOrganizationInput) (*GetOrganizationOutput, error) {
	org, err := uc.orgRepository.FindByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	return &GetOrganizationOutput{
		Organization: org,
	}, nil
}
