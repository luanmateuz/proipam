package network

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/internal/usecase/audit"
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
	audit             *audit.Recorder
}

func NewDeleteNetworkUseCase(networkRepository ports.NetworkRepository, recorder *audit.Recorder) *DeleteNetworkUseCase {
	return &DeleteNetworkUseCase{
		networkRepository: networkRepository,
		audit:             recorder,
	}
}

func (uc *DeleteNetworkUseCase) Execute(ctx context.Context, input DeleteNetworkInput) (*DeleteNetworkOutput, error) {
	err := uc.audit.Run(ctx, func(ctx context.Context) (*entity.AuditEvent, error) {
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

		return audit.Deleted(entity.AuditNetwork, block.ID, block)
	})
	if err != nil {
		return nil, err
	}

	return &DeleteNetworkOutput{
		Success: true,
	}, nil
}
