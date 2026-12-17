package organization

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/internal/usecase/audit"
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
	audit         *audit.Recorder
}

func NewDeleteOrganizationUseCase(orgRepository ports.OrganizationRepository, recorder *audit.Recorder) *DeleteOrganizationUseCase {
	return &DeleteOrganizationUseCase{
		orgRepository: orgRepository,
		audit:         recorder,
	}
}

func (uc *DeleteOrganizationUseCase) Execute(ctx context.Context, input DeleteOrganizationInput) (*DeleteOrganizationOutput, error) {
	err := uc.audit.Run(ctx, func(ctx context.Context) (*entity.AuditEvent, error) {
		// The organization is read, not only checked, to record how it was before the deletion.
		org, err := uc.orgRepository.FindByID(ctx, input.ID)
		if err != nil {
			return nil, err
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

		return audit.Deleted(entity.AuditOrganization, org.ID, org)
	})
	if err != nil {
		return nil, err
	}

	return &DeleteOrganizationOutput{
		Success: true,
	}, nil
}
