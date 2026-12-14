package network

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/internal/usecase/audit"
	"github.com/luanmateuz/proipam/pkg/errors"
)

type CreateNetworkInput struct {
	OrganizationID int
	Network        string // Network Block
	CIDR           int
	Description    string
	Tags           []string
}

type CreateNetworkOutput struct {
	Network *entity.Network
}

type CreateNetworkUseCase struct {
	networkRepository ports.NetworkRepository
	orgRepository     ports.OrganizationRepository
	audit             *audit.Recorder
}

func NewCreateNetworkUseCase(networkRepository ports.NetworkRepository, organizationRepository ports.OrganizationRepository, recorder *audit.Recorder) *CreateNetworkUseCase {
	return &CreateNetworkUseCase{
		networkRepository: networkRepository,
		orgRepository:     organizationRepository,
		audit:             recorder,
	}
}

func (uc *CreateNetworkUseCase) Execute(ctx context.Context, input CreateNetworkInput) (*CreateNetworkOutput, error) {
	var networkBlock *entity.Network

	// The overlap check reads the other blocks inside the transaction, so two concurrent
	// creations cannot both pass it.
	err := uc.audit.Run(ctx, func(ctx context.Context) (*entity.AuditEvent, error) {
		exists, err := uc.orgRepository.Exists(ctx, input.OrganizationID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, errors.NewNotFoundError(input.OrganizationID, "organization")
		}

		networkBlock, err = entity.NewNetwork(input.OrganizationID, input.Network, input.CIDR, input.Description, input.Tags)
		if err != nil {
			return nil, err
		}

		exists, err = uc.networkRepository.ExistsByNetworkCIDR(ctx, networkBlock.OrganizationID, networkBlock.Network, networkBlock.CIDR)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.NewConflictError("network", "a network block with this network and cidr already exists for this organization")
		}

		siblings, err := uc.networkRepository.FindByOrganizationID(ctx, input.OrganizationID)
		if err != nil {
			return nil, err
		}

		if err := networkBlock.ValidateNoOverlap(siblings); err != nil {
			return nil, err
		}

		if err := uc.networkRepository.Create(ctx, networkBlock); err != nil {
			return nil, err
		}

		return audit.Created(entity.AuditNetwork, networkBlock.ID, networkBlock)
	})
	if err != nil {
		return nil, err
	}

	return &CreateNetworkOutput{
		Network: networkBlock,
	}, nil
}
