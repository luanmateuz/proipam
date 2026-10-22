package network

import (
	"context"

	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/pkg/errors"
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
	block, err := uc.networkRepository.FindByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	subnetCount, err := uc.networkRepository.CountSubnets(ctx, block.ID)
	if err != nil {
		return nil, err
	}
	if subnetCount > 0 {
		return nil, errors.NewCoreRuleError("network_has_subnets", "cannot delete block with existing subnets")
	}

	if err := uc.networkRepository.Delete(ctx, input.ID); err != nil {
		return nil, err
	}

	return &DeleteNetworkOutput{
		Success: true,
	}, nil
}
