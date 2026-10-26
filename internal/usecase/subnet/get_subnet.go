package subnet

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/ports"
)

type GetSubnetInput struct {
	ID int
}

type GetSubnetOutput struct {
	Subnet     *entity.Subnet
	Network    *entity.Network
	Statistics *service.SubnetStatistics
}

type GetSubnetUseCase struct {
	subnetRepository  ports.SubnetRepository
	networkRepository ports.NetworkRepository
	calculator        *service.IPCalculator
}

func NewGetSubnetUseCase(subnetRepo ports.SubnetRepository,
	networkRepository ports.NetworkRepository,
	calculator *service.IPCalculator,
) *GetSubnetUseCase {
	return &GetSubnetUseCase{
		subnetRepository:  subnetRepo,
		networkRepository: networkRepository,
		calculator:        calculator,
	}
}

func (uc *GetSubnetUseCase) Execute(ctx context.Context, input GetSubnetInput) (*GetSubnetOutput, error) {
	subnet, err := uc.subnetRepository.FindByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	networkBlock, err := uc.networkRepository.FindByID(ctx, subnet.NetworkID)
	if err != nil {
		return nil, err
	}

	statistics := uc.calculator.GetSubnetStatistics(subnet)

	return &GetSubnetOutput{
		Subnet:     subnet,
		Network:    networkBlock,
		Statistics: statistics,
	}, nil
}
