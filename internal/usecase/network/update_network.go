package network

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
)

type UpdateNetworkInput struct {
	ID          int
	Description string
	Tags        []string
}

type UpdateNetworkOutput struct {
	Network *entity.Network
}

type UpdateNetworkUseCase struct {
	networkRepository ports.NetworkRepository
}

func NewUpdateNetworkUseCase(networkRepository ports.NetworkRepository) *UpdateNetworkUseCase {
	return &UpdateNetworkUseCase{
		networkRepository: networkRepository,
	}
}

func (uc *UpdateNetworkUseCase) Execute(ctx context.Context, input UpdateNetworkInput) (*UpdateNetworkOutput, error) {
	network, err := uc.networkRepository.FindByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	// Update values
	if err := network.Update(input.Description, input.Tags); err != nil {
		return nil, err
	}

	if err := uc.networkRepository.Update(ctx, network); err != nil {
		return nil, err
	}

	return &UpdateNetworkOutput{
		Network: network,
	}, nil
}
