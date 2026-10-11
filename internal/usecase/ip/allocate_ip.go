package ip

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain"
	"github.com/luanmateuz/proipam/internal/ports"
)

type AllocateIPInput struct {
	SubnetID   int
	IPAddress  string
	MACAddress string
	Status     domain.AllocationStatus
	Hostname   string
	Note       string
}

type AllocateIPOutput struct {
	IP *domain.IP
}

type AllocateIPUseCase struct {
	ipRepo     ports.IPRepository
	subnetRepo ports.SubnetRepository
}

func NewAllocateIPUseCase(ipRepo ports.IPRepository, subnetRepo ports.SubnetRepository) *AllocateIPUseCase {
	return &AllocateIPUseCase{
		ipRepo:     ipRepo,
		subnetRepo: subnetRepo,
	}
}

func (uc *AllocateIPUseCase) Execute(ctx context.Context, input AllocateIPInput) (*AllocateIPOutput, error) {
	_, err := uc.subnetRepo.FindByID(ctx, input.SubnetID)
	if err != nil {
		return nil, err
	}

	ip, err := domain.NewIP(
		input.SubnetID,
		input.IPAddress,
		input.MACAddress,
		input.Status,
		input.Hostname,
		input.Note,
	)
	if err != nil {
		return nil, err
	}

	// TODO: validate ip allocation in subnet
	// TODO: check ip already allocated

	if err := uc.ipRepo.Create(ctx, ip); err != nil {
		return nil, err
	}

	return &AllocateIPOutput{
		IP: ip,
	}, nil
}
