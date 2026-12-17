package ip

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/ports"
)

type ListSubnetIPsInput struct {
	SubnetID int
	Page     int
	Limit    int
}

type ListSubnetIPsOutput struct {
	Subnet      *entity.Subnet
	IPAddresses []service.SubnetIPAddress
	Total       int // Usable address of subnet
	Page        int
	Limit       int
}

type ListSubnetIPsUseCase struct {
	ipRepo        ports.IPRepository
	subnetRepo    ports.SubnetRepository
	discoveryRepo ports.DiscoveryRepository
	calculator    *service.IPCalculator
}

func NewListSubnetIPsUseCase(
	ipRepo ports.IPRepository,
	subnetRepo ports.SubnetRepository,
	discoveryRepo ports.DiscoveryRepository,
	calculator *service.IPCalculator,
) *ListSubnetIPsUseCase {
	return &ListSubnetIPsUseCase{
		ipRepo:        ipRepo,
		subnetRepo:    subnetRepo,
		discoveryRepo: discoveryRepo,
		calculator:    calculator,
	}
}

func (uc *ListSubnetIPsUseCase) Execute(ctx context.Context, input ListSubnetIPsInput) (*ListSubnetIPsOutput, error) {
	if input.Page < 1 {
		input.Page = 1
	}

	if input.Limit < 1 || input.Limit > 100 {
		input.Limit = 10
	}

	subnet, err := uc.subnetRepo.FindByID(ctx, input.SubnetID)
	if err != nil {
		return nil, err
	}

	offset := (input.Page - 1) * input.Limit
	ipAddresses := uc.calculator.EnumerateSubnetIPAddresses(subnet, offset, input.Limit)

	if len(ipAddresses) > 0 {
		wanted := make([]string, 0, len(ipAddresses))
		for _, ipAddress := range ipAddresses {
			wanted = append(wanted, ipAddress.IPAddress)
		}

		allocations, err := uc.ipRepo.FindBySubnetIDAndIPAddresses(ctx, subnet.ID, wanted)
		if err != nil {
			return nil, err
		}

		ipAddresses = uc.calculator.ApplyIPAllocations(ipAddresses, allocations)

		// Discovery evidence for the same page
		discovered, err := uc.discoveryRepo.FindBySubnetIDAndIPAddresses(ctx, subnet.ID, wanted)
		if err != nil {
			return nil, err
		}

		ipAddresses = uc.calculator.ApplyIPDiscovery(ipAddresses, discovered)
	}

	return &ListSubnetIPsOutput{
		Subnet:      subnet,
		IPAddresses: ipAddresses,
		Total:       subnet.GetUsableIPs(),
		Page:        input.Page,
		Limit:       input.Limit,
	}, nil
}
