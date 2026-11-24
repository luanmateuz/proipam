package network

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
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
}

func NewCreateNetworkUseCase(networkRepository ports.NetworkRepository, organizationRepository ports.OrganizationRepository) *CreateNetworkUseCase {
	return &CreateNetworkUseCase{
		networkRepository: networkRepository,
		orgRepository:     organizationRepository,
	}
}

func (uc *CreateNetworkUseCase) Execute(ctx context.Context, input CreateNetworkInput) (*CreateNetworkOutput, error) {
	exists, err := uc.orgRepository.Exists(ctx, input.OrganizationID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.NewNotFoundError(input.OrganizationID, "organization")
	}

	networkBlock, err := entity.NewNetwork(input.OrganizationID, input.Network, input.CIDR, input.Description, input.Tags)
	if err != nil {
		return nil, err
	}

	exists, err = uc.networkRepository.ExistsByNetworkCIDR(ctx, input.OrganizationID, input.Network, input.CIDR)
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

	if err = uc.networkRepository.Create(ctx, networkBlock); err != nil {
		return nil, err
	}

	return &CreateNetworkOutput{
		Network: networkBlock,
	}, nil
}
