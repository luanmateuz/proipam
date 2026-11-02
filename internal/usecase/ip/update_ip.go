package ip

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/pkg/errors"
)

type UpdateIPInput struct {
	ID         int
	IPAddress  string
	MACAddress string
	Hostname   string
	Note       string
	Status     entity.AllocationStatus
}

type UpdateIPOutput struct {
	IP *entity.IP
}

type UpdateIPUseCase struct {
	ipRepo     ports.IPRepository
	subnetRepo ports.SubnetRepository
	calculator *service.IPCalculator
}

func NewUpdateIPUseCase(ipRepo ports.IPRepository, subnetRepo ports.SubnetRepository, calculator *service.IPCalculator) *UpdateIPUseCase {
	return &UpdateIPUseCase{
		ipRepo:     ipRepo,
		subnetRepo: subnetRepo,
		calculator: calculator,
	}
}

func (uc *UpdateIPUseCase) Execute(ctx context.Context, input UpdateIPInput) (*UpdateIPOutput, error) {
	ip, err := uc.ipRepo.FindByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	previousAddress := ip.IPAddress

	if err := ip.Update(input.IPAddress, input.MACAddress, input.Status, input.Hostname, input.Note); err != nil {
		return nil, err
	}

	if input.IPAddress != previousAddress {
		subnet, err := uc.subnetRepo.FindByID(ctx, ip.SubnetID)
		if err != nil {
			return nil, err
		}

		if err := uc.calculator.ValidateIPAllocationInSubnet(ip, subnet); err != nil {
			return nil, err
		}

		exists, err := uc.ipRepo.ExistsInSubnet(ctx, ip.SubnetID, ip.IPAddress)
		if err != nil {
			return nil, err
		}

		if exists {
			return nil, errors.NewConflictError("ip", "ip address is already allocated in this subnet")
		}
	}

	if err := uc.ipRepo.Update(ctx, ip); err != nil {
		return nil, err
	}

	return &UpdateIPOutput{
		IP: ip,
	}, nil
}
