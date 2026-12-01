package network

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/internal/usecase/audit"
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
	audit             *audit.Recorder
}

func NewUpdateNetworkUseCase(networkRepository ports.NetworkRepository, recorder *audit.Recorder) *UpdateNetworkUseCase {
	return &UpdateNetworkUseCase{
		networkRepository: networkRepository,
		audit:             recorder,
	}
}

func (uc *UpdateNetworkUseCase) Execute(ctx context.Context, input UpdateNetworkInput) (*UpdateNetworkOutput, error) {
	var network *entity.Network

	err := uc.audit.Run(ctx, func(ctx context.Context) (*entity.AuditEvent, error) {
		var err error

		network, err = uc.networkRepository.FindByID(ctx, input.ID)
		if err != nil {
			return nil, err
		}

		before, err := audit.Snapshot(network)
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

		return audit.Updated(entity.AuditNetwork, network.ID, before, network)
	})
	if err != nil {
		return nil, err
	}

	return &UpdateNetworkOutput{
		Network: network,
	}, nil
}
