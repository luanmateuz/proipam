package organization

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/pkg/errors"
)

type UpdateOrganizationInput struct {
	ID          int
	Name        string
	Code        string
	Description string
	Contact     string
}

type UpdateOrganizationOutput struct {
	Organization *entity.Organization
}

type UpdateOrganizationUseCase struct {
	orgRepository ports.OrganizationRepository
}

func NewUpdateOrganizationUseCase(orgRepository ports.OrganizationRepository) *UpdateOrganizationUseCase {
	return &UpdateOrganizationUseCase{
		orgRepository: orgRepository,
	}
}

func (uc *UpdateOrganizationUseCase) Execute(ctx context.Context, input UpdateOrganizationInput) (*UpdateOrganizationOutput, error) {
	org, err := uc.orgRepository.FindByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	exists, err := uc.orgRepository.ExistsByCode(ctx, entity.NormalizeOrganizationCode(input.Code), org.ID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.NewConflictError("organization", "organization with this code already exists")
	}

	if err := org.Update(input.Name, input.Code, input.Description, input.Contact); err != nil {
		return nil, err
	}

	if err := uc.orgRepository.Update(ctx, org); err != nil {
		return nil, err
	}

	return &UpdateOrganizationOutput{
		Organization: org,
	}, nil
}
