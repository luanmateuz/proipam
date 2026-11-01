package ip

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/pkg/errors"
)

type UpdateIPInput struct {
	ID         int
	IPAddress  string
	MacAddress string
	Hostname   string
	Note       string
	Status     entity.AllocationStatus
}

type UpdateIPOutput struct {
	IP *entity.IP
}

type UpdateIPUseCase struct {
	ipRepo ports.IPRepository
}

func NewUpdateIPUseCase(ipRepo ports.IPRepository) *UpdateIPUseCase {
	return &UpdateIPUseCase{
		ipRepo: ipRepo,
	}
}

func (uc *UpdateIPUseCase) Execute(ctx context.Context, input UpdateIPInput) (*UpdateIPOutput, error) {
	ip, err := uc.ipRepo.FindByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	if input.IPAddress != ip.IPAddress {
		exists, err := uc.ipRepo.ExistsInSubnet(ctx, ip.SubnetID, input.IPAddress)
		if err != nil {
			return nil, err
		}

		if exists {
			return nil, errors.NewConflictError("ip", "ip address is already allocated in this subnet")
		}
	}

	if err := ip.Update(input.IPAddress, input.MacAddress, input.Status, input.Hostname, input.Note); err != nil {
		return nil, err
	}

	if err := uc.ipRepo.Update(ctx, ip); err != nil {
		return nil, err
	}

	return &UpdateIPOutput{
		IP: ip,
	}, nil
}
