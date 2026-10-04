package organization

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain"
	"github.com/luanmateuz/proipam/internal/ports"
)

type CreateOrganizationInput struct {
	Name        string
	Code        string
	Description string
	Contact     string
}

type CreateOrganizationOutput struct {
	Organization *domain.Organization
}

type CreateOrganizationUseCase struct {
	orgRepository ports.OrganizationRepository
}

func NewCreateOrganizationUseCase(orgRepository ports.OrganizationRepository) *CreateOrganizationUseCase {
	return &CreateOrganizationUseCase{
		orgRepository: orgRepository,
	}
}

func (uc *CreateOrganizationUseCase) Execute(ctx context.Context, input CreateOrganizationInput) (*CreateOrganizationOutput, error) {
	org, err := domain.NewOrganization(
		input.Name, input.Code, input.Description, input.Contact,
	)
	if err != nil {
		return nil, err
	}

	if err := uc.orgRepository.Create(ctx, org); err != nil {
		return nil, err
	}

	return &CreateOrganizationOutput{
		Organization: org,
	}, nil
}
