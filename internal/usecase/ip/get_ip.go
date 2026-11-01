package ip

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
)

type GetIPInput struct {
	ID int
}

type GetIPOutput struct {
	IP      *entity.IP
	Subnet  *entity.Subnet
	Network *entity.Network
}

type GetIPUseCase struct {
	ipRepo      ports.IPRepository
	subnetRepo  ports.SubnetRepository
	networkRepo ports.NetworkRepository
}

func NewGetIPUseCase(ipRepo ports.IPRepository, subnetRepo ports.SubnetRepository, networkRepo ports.NetworkRepository) *GetIPUseCase {
	return &GetIPUseCase{
		ipRepo:      ipRepo,
		subnetRepo:  subnetRepo,
		networkRepo: networkRepo,
	}
}

func (uc *GetIPUseCase) Execute(ctx context.Context, input GetIPInput) (*GetIPOutput, error) {
	ipAllocation, err := uc.ipRepo.FindByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	subnet, err := uc.subnetRepo.FindByID(ctx, ipAllocation.SubnetID)
	if err != nil {
		return nil, err
	}

	networkBlock, err := uc.networkRepo.FindByID(ctx, subnet.NetworkID)
	if err != nil {
		return nil, err
	}

	return &GetIPOutput{
		IP:      ipAllocation,
		Subnet:  subnet,
		Network: networkBlock,
	}, nil
}
