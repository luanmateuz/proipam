package organization

import (
	"context"

	"github.com/luanmateuz/proipam/internal/ports"
)

type DeleteOrganizationInput struct {
	ID int
}

type DeleteOrganizationOutput struct {
	Success bool
}

type DeleteOrganizationUseCase struct {
	orgRepository ports.OrganizationRepository
}

func NewDeleteOrganizationUseCase(orgRepository ports.OrganizationRepository) *DeleteOrganizationUseCase {
	return &DeleteOrganizationUseCase{
		orgRepository: orgRepository,
	}
}

func (uc *DeleteOrganizationUseCase) Execute(ctx context.Context, input DeleteOrganizationInput) (*DeleteOrganizationOutput, error) {
	if err := uc.orgRepository.Delete(ctx, input.ID); err != nil {
		return nil, err
	}

	return &DeleteOrganizationOutput{
		Success: true,
	}, nil
}
