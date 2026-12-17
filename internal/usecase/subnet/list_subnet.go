package subnet

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/ports"
)

type ListSubnetInput struct {
	NetworkID int
	Page      int
	Limit     int
}

type SubnetSummary struct {
	Subnet       *entity.Subnet
	TotalIPs     uint32
	UsableIPs    uint32
	AllocatedIPs uint32
	AvailableIPs uint32
	Utilization  float64
}

type ListSubnetOutput struct {
	Subnets []*SubnetSummary
	Total   int
}

type ListSubnetUseCase struct {
	subnetRepository ports.SubnetRepository
	ipRepository     ports.IPRepository
	calculator       *service.IPCalculator
}

func NewListSubnetUseCase(subnetRepo ports.SubnetRepository, ipRepository ports.IPRepository, calculator *service.IPCalculator) *ListSubnetUseCase {
	return &ListSubnetUseCase{
		subnetRepository: subnetRepo,
		ipRepository:     ipRepository,
		calculator:       calculator,
	}
}

func (uc *ListSubnetUseCase) Execute(ctx context.Context, input ListSubnetInput) (*ListSubnetOutput, error) {
	var subnets []*entity.Subnet
	var totalCount int64
	var err error

	if input.Page < 1 {
		input.Page = 1
	}
	if input.Limit < 1 || input.Limit > 100 {
		input.Limit = 10
	}

	offset := (input.Page - 1) * input.Limit

	if input.NetworkID > 0 {
		subnets, totalCount, err = uc.subnetRepository.FindByNetworkIDWithPagination(ctx, input.NetworkID, input.Limit, offset)
	} else {
		subnets, totalCount, err = uc.subnetRepository.FindAllWithPagination(ctx, input.Limit, offset)
	}

	if err != nil {
		return nil, err
	}

	counts := map[int]ports.IPAllocationCounts{}
	if len(subnets) > 0 {
		subnetIDs := make([]int, 0, len(subnets))
		for _, subnet := range subnets {
			subnetIDs = append(subnetIDs, subnet.ID)
		}

		counts, err = uc.ipRepository.CountByStatusForSubnetIDs(ctx, subnetIDs)
		if err != nil {
			return nil, err
		}
	}

	summaries := make([]*SubnetSummary, 0, len(subnets))
	for _, subnet := range subnets {
		allocations := counts[subnet.ID]
		stats := uc.calculator.GetSubnetStatistics(subnet, allocations.Assigned, allocations.Reserved)

		summaries = append(summaries, &SubnetSummary{
			Subnet:       subnet,
			TotalIPs:     stats.TotalIPs,
			UsableIPs:    stats.UsableIPs,
			AllocatedIPs: stats.AllocatedIPs,
			AvailableIPs: stats.AvailableIPs,
			Utilization:  stats.Utilization,
		})
	}

	return &ListSubnetOutput{
		Subnets: summaries,
		Total:   int(totalCount),
	}, nil
}
