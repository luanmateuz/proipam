package organization

import (
	"context"

	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/pkg/errors"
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
	exists, err := uc.orgRepository.Exists(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.NewNotFoundError(input.ID, "organization")
	}

	// Check if organization has networks blocks
	networksBlock, err := uc.orgRepository.CountNetworkBlocks(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	if networksBlock > 0 {
		return nil, errors.NewCoreRuleError("organization_has_networks", "cannot delete organization with existing network blocks")
	}

	// Delete organization
	if err := uc.orgRepository.Delete(ctx, input.ID); err != nil {
		return nil, err
	}

	return &DeleteOrganizationOutput{
		Success: true,
	}, nil
}
