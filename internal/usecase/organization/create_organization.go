package organization

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/internal/usecase/audit"
	"github.com/luanmateuz/proipam/pkg/errors"
)

type CreateOrganizationInput struct {
	Name        string
	Code        string
	Description string
	Contact     string
}

type CreateOrganizationOutput struct {
	Organization *entity.Organization
}

type CreateOrganizationUseCase struct {
	orgRepository ports.OrganizationRepository
	audit         *audit.Recorder
}

func NewCreateOrganizationUseCase(orgRepository ports.OrganizationRepository, recorder *audit.Recorder) *CreateOrganizationUseCase {
	return &CreateOrganizationUseCase{
		orgRepository: orgRepository,
		audit:         recorder,
	}
}

func (uc *CreateOrganizationUseCase) Execute(ctx context.Context, input CreateOrganizationInput) (*CreateOrganizationOutput, error) {
	var org *entity.Organization

	err := uc.audit.Run(ctx, func(ctx context.Context) (*entity.AuditEvent, error) {
		exists, err := uc.orgRepository.ExistsByCode(ctx, entity.NormalizeOrganizationCode(input.Code), 0)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.NewConflictError("organization", "organization with this code already exists")
		}

		org, err = entity.NewOrganization(
			input.Name, input.Code, input.Description, input.Contact,
		)
		if err != nil {
			return nil, err
		}

		if err := uc.orgRepository.Create(ctx, org); err != nil {
			return nil, err
		}

		return audit.Created(entity.AuditOrganization, org.ID, org)
	})
	if err != nil {
		return nil, err
	}

	return &CreateOrganizationOutput{
		Organization: org,
	}, nil
}
