package ip

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain"
	"github.com/luanmateuz/proipam/internal/ports"
)

type ListIPInput struct {
	SubnetID int // optional: filter by subnet ID
}

type AllocationSummary struct {
	Allocation *domain.IP
	Subnet     *domain.Subnet
}

type ListIPOutput struct {
	IPs   []*AllocationSummary
	Total int
}

type ListIPUseCase struct {
	ipRepo     ports.IPRepository
	subnetRepo ports.SubnetRepository
}

func NewListIPUseCase(ipRepo ports.IPRepository, subnetRepo ports.SubnetRepository) *ListIPUseCase {
	return &ListIPUseCase{
		ipRepo:     ipRepo,
		subnetRepo: subnetRepo,
	}
}

func (uc *ListIPUseCase) Execute(ctx context.Context, input ListIPInput) (*ListIPOutput, error) {
	var allocations []*domain.IP // ip allocations
	var err error

	if input.SubnetID > 0 {
		allocations, err = uc.ipRepo.FindBySubnetID(ctx, input.SubnetID)
	} else {
		allocations, err = uc.ipRepo.FindAll(ctx)
	}

	if err != nil {
		return nil, err
	}

	summaries := make([]*AllocationSummary, 0, len(allocations))

	// keep track of fetched subnets to avoid duplicates queries (simple cache)
	subnetCache := make(map[int]*domain.Subnet)
	for _, allocation := range allocations {
		subnet, exists := subnetCache[allocation.SubnetID]
		if !exists {
			subnet, err = uc.subnetRepo.FindByID(ctx, allocation.SubnetID)
			if err != nil {
				return nil, err
			}

			subnetCache[allocation.SubnetID] = subnet
		}

		summaries = append(summaries, &AllocationSummary{
			Allocation: allocation,
			Subnet:     subnet,
		})
	}

	return &ListIPOutput{
		IPs:   summaries,
		Total: len(summaries),
	}, nil
}
