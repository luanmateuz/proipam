package organization

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain"
	"github.com/luanmateuz/proipam/internal/ports"
)

type UpdateOrganizationInput struct {
	ID          int
	Name        string
	Code        string
	Description string
	Contact     string
}

type UpdateOrganizationOutput struct {
	Organization *domain.Organization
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
