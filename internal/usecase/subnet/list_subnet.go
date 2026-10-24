package subnet

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
)

type ListSubnetInput struct{}

type ListSubnetOutput struct {
	Subnets []*entity.Subnet
}

type ListSubnetUseCase struct {
	subnetRepository ports.SubnetRepository
}

func NewListSubnetUseCase(subnetRepo ports.SubnetRepository) *ListSubnetUseCase {
	return &ListSubnetUseCase{
		subnetRepository: subnetRepo,
	}
}

func (uc *ListSubnetUseCase) Execute(ctx context.Context, input ListSubnetInput) (*ListSubnetOutput, error) {
	var subnets []*entity.Subnet
	var err error

	subnets, err = uc.subnetRepository.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	return &ListSubnetOutput{
		Subnets: subnets,
	}, nil
}
