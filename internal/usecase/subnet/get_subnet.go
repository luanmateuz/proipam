package subnet

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain"
	"github.com/luanmateuz/proipam/internal/ports"
)

type GetSubnetInput struct {
	ID int
}

type GetSubnetOutput struct {
	Subnet *domain.Subnet
}

type GetSubnetUseCase struct {
	subnetRepository ports.SubnetRepository
}

func NewGetSubnetUseCase(subnetRepo ports.SubnetRepository) *GetSubnetUseCase {
	return &GetSubnetUseCase{
		subnetRepository: subnetRepo,
	}
}

func (uc *GetSubnetUseCase) Execute(ctx context.Context, input GetSubnetInput) (*GetSubnetOutput, error) {
	subnet, err := uc.subnetRepository.FindByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	return &GetSubnetOutput{
		Subnet: subnet,
	}, nil
}
