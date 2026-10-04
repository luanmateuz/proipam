package network

import (
	"context"

	"github.com/luanmateuz/proipam/internal/ports"
)

type DeleteNetworkInput struct {
	ID int
}

type DeleteNetworkOutput struct {
	Success bool
}

type DeleteNetworkUseCase struct {
	networkRepository ports.NetworkRepository
}

func NewDeleteNetworkUseCase(networkRepository ports.NetworkRepository) *DeleteNetworkUseCase {
	return &DeleteNetworkUseCase{
		networkRepository: networkRepository,
	}
}

func (uc *DeleteNetworkUseCase) Execute(ctx context.Context, input DeleteNetworkInput) (*DeleteNetworkOutput, error) {
	err := uc.networkRepository.Delete(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	return &DeleteNetworkOutput{
		Success: true,
	}, nil
}
