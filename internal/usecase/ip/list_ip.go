package ip

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
)

type ListIPInput struct {
	SubnetID int // optional: filter by subnet ID
	Page     int
	Limit    int
}

type AllocationSummary struct {
	Allocation *entity.IP
	Subnet     *entity.Subnet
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
	var allocations []*entity.IP // ip allocations
	var err error

	var totalCount int64

	if input.Page < 1 {
		input.Page = 1
	}
	if input.Limit < 1 || input.Limit > 100 {
		input.Limit = 10
	}

	offset := (input.Page - 1) * input.Limit

	if input.SubnetID > 0 {
		allocations, totalCount, err = uc.ipRepo.FindBySubnetID(ctx, input.SubnetID, input.Limit, offset)
	} else {
		allocations, totalCount, err = uc.ipRepo.FindAll(ctx, input.Limit, offset)
	}

	if err != nil {
		return nil, err
	}

	summaries := make([]*AllocationSummary, 0, len(allocations))

	// keep track of fetched subnets to avoid duplicates queries (simple cache)
	subnetCache := make(map[int]*entity.Subnet)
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
		Total: int(totalCount),
	}, nil
}
