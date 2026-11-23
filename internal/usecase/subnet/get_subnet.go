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
	ipRepository      ports.IPRepository
	calculator        *service.IPCalculator
}

func NewGetSubnetUseCase(subnetRepo ports.SubnetRepository,
	networkRepository ports.NetworkRepository,
	ipRepository ports.IPRepository,
	calculator *service.IPCalculator,
) *GetSubnetUseCase {
	return &GetSubnetUseCase{
		subnetRepository:  subnetRepo,
		networkRepository: networkRepository,
		ipRepository:      ipRepository,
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

	counts, err := uc.ipRepository.CountByStatusForSubnetIDs(ctx, []int{subnet.ID})
	if err != nil {
		return nil, err
	}

	allocations := counts[subnet.ID]
	statistics := uc.calculator.GetSubnetStatistics(subnet, allocations.Assigned, allocations.Reserved)

	return &GetSubnetOutput{
		Subnet:     subnet,
		Network:    networkBlock,
		Statistics: statistics,
	}, nil
}
