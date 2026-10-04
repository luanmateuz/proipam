package network

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain"
	"github.com/luanmateuz/proipam/internal/ports"
)

type GetNetworkInput struct {
	ID int
}

type GetNetworkOutput struct {
	Network *domain.Network
}

type GetNetworkUseCase struct {
	networkRepository ports.NetworkRepository
}

func NewGetNetworkUseCase(networkRepository ports.NetworkRepository) *GetNetworkUseCase {
	return &GetNetworkUseCase{
		networkRepository: networkRepository,
	}
}

func (uc *GetNetworkUseCase) Execute(ctx context.Context, input GetNetworkInput) (*GetNetworkOutput, error) {
	networkBlock, err := uc.networkRepository.FindByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	return &GetNetworkOutput{
		Network: networkBlock,
	}, nil
}
