package network

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/ports"
)

type GetNetworkInput struct {
	ID int
}

type GetNetworkOutput struct {
	Network    *entity.Network
	Statistics *service.NetworkBlockStatistics
}

type GetNetworkUseCase struct {
	networkRepository ports.NetworkRepository
	ipRepository      ports.IPRepository
	calculator        *service.IPCalculator
}

func NewGetNetworkUseCase(networkRepository ports.NetworkRepository,
	ipRepository ports.IPRepository,
	calculator *service.IPCalculator,
) *GetNetworkUseCase {
	return &GetNetworkUseCase{
		networkRepository: networkRepository,
		ipRepository:      ipRepository,
		calculator:        calculator,
	}
}

func (uc *GetNetworkUseCase) Execute(ctx context.Context, input GetNetworkInput) (*GetNetworkOutput, error) {
	networkBlock, err := uc.networkRepository.FindByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	subnetCount, err := uc.networkRepository.CountSubnets(ctx, networkBlock.ID)
	if err != nil {
		return nil, err
	}

	allocations, err := uc.ipRepository.CountByNetworkBlockID(ctx, networkBlock.ID)
	if err != nil {
		return nil, err
	}

	statistics := uc.calculator.GetNetworkBlockStatistics(networkBlock, int(subnetCount), int(allocations))

	return &GetNetworkOutput{
		Network:    networkBlock,
		Statistics: statistics,
	}, nil
}
