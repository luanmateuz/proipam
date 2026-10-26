package organization

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
)

type ListOrganizationInput struct {
	ActiveOnly bool
	Page       int
	Limit      int
}

type ListOrganizationOutput struct {
	Organizations []*entity.Organization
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
	var organizations []*entity.Organization
	var err error

	var totalCount int64

	if input.Page < 1 {
		input.Page = 1
	}
	offset := (input.Page - 1) * input.Limit

	if input.ActiveOnly {
		organizations, totalCount, err = uc.orgRepository.FindAllActive(ctx, input.Limit, offset)
	} else {
		organizations, totalCount, err = uc.orgRepository.FindAll(ctx, input.Limit, offset)
	}

	if err != nil {
		return nil, err
	}

	return &ListOrganizationOutput{
		Organizations: organizations,
		Total:         int(totalCount),
	}, nil
}
