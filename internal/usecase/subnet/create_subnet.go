package subnet

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/internal/usecase/audit"
	"github.com/luanmateuz/proipam/pkg/errors"
)

type CreateSubnetInput struct {
	NetworkID   int
	Network     string
	CIDR        int
	Name        string
	Description string
	VlanID      *int
}

type CreateSubnetOutput struct {
	Subnet *entity.Subnet
}

type CreateSubnetUseCase struct {
	networkRepository ports.NetworkRepository
	subnetRepository  ports.SubnetRepository
	audit             *audit.Recorder
}

func NewCreateSubnetUseCase(networkRepository ports.NetworkRepository, subnetRepository ports.SubnetRepository, recorder *audit.Recorder) *CreateSubnetUseCase {
	return &CreateSubnetUseCase{
		networkRepository: networkRepository,
		subnetRepository:  subnetRepository,
		audit:             recorder,
	}
}

func (uc *CreateSubnetUseCase) Execute(ctx context.Context, input CreateSubnetInput) (*CreateSubnetOutput, error) {
	var subnet *entity.Subnet

	// The overlap check reads the other subnets inside the transaction, so two concurrent
	// creations cannot both pass it.
	err := uc.audit.Run(ctx, func(ctx context.Context) (*entity.AuditEvent, error) {
		networkBlock, err := uc.networkRepository.FindByID(ctx, input.NetworkID)
		if err != nil {
			return nil, err
		}

		subnet, err = entity.NewSubnet(
			input.NetworkID,
			input.Name,
			input.Network,
			input.CIDR,
			input.VlanID,
			input.Description,
		)
		if err != nil {
			return nil, err
		}

		if err := subnet.ValidateWithinNetworkBlock(networkBlock); err != nil {
			return nil, err
		}

		exists, err := uc.subnetRepository.ExistsByNetworkCIDR(ctx, subnet.NetworkID, subnet.Network, subnet.CIDR)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.NewConflictError("subnet", "a subnet with this network and cidr already exists for this network block")
		}

		siblings, err := uc.subnetRepository.FindByNetworkBlockID(ctx, input.NetworkID)
		if err != nil {
			return nil, err
		}

		if err := subnet.ValidateNoOverlap(siblings); err != nil {
			return nil, err
		}

		if err := uc.subnetRepository.Create(ctx, subnet); err != nil {
			return nil, err
		}

		return audit.Created(entity.AuditSubnet, subnet.ID, subnet)
	})
	if err != nil {
		return nil, err
	}

	return &CreateSubnetOutput{
		Subnet: subnet,
	}, nil
}
