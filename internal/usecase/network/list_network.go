package network

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/ports"
)

type ListNetworkInput struct {
	Page  int
	Limit int
}

type NetworkSummary struct {
	Network      *entity.Network
	TotalIPs     uint32
	UsableIPs    uint32
	AllocatedIPs uint32
	AvailableIPs uint32
	SubnetCount  uint32
	Utilization  float64
}

type ListNetworkOuput struct {
	Networks []*NetworkSummary
	Total    int
}

type ListNetworkUseCase struct {
	networkRepository ports.NetworkRepository
	subnetRepository  ports.SubnetRepository
	ipRepository      ports.IPRepository
	calculator        *service.IPCalculator
}

func NewListNetworkUseCase(networkRepository ports.NetworkRepository,
	subnetRepository ports.SubnetRepository,
	ipRepository ports.IPRepository,
	calculator *service.IPCalculator,
) *ListNetworkUseCase {
	return &ListNetworkUseCase{
		networkRepository: networkRepository,
		subnetRepository:  subnetRepository,
		ipRepository:      ipRepository,
		calculator:        calculator,
	}
}

func (uc *ListNetworkUseCase) Execute(ctx context.Context, input ListNetworkInput) (*ListNetworkOuput, error) {
	var networks []*entity.Network
	var err error

	var totalCount int64

	if input.Page < 1 {
		input.Page = 1
	}
	offset := (input.Page - 1) * input.Limit

	networks, totalCount, err = uc.networkRepository.FindAll(ctx, input.Limit, offset)
	if err != nil {
		return nil, err
	}

	summaries := make([]*NetworkSummary, 0)
	for _, networkBlock := range networks {
		subnetCount, err := uc.networkRepository.CountSubnets(ctx, networkBlock.ID)
		if err != nil {
			return nil, err
		}

		allocatedCount, err := uc.ipRepository.CountByNetworkBlockID(ctx, networkBlock.ID)
		if err != nil {
			return nil, err
		}

		totalIPs := networkBlock.GetTotalIPs()
		usableIPs := networkBlock.GetUsableIPs()
		allocatedIPs := int(allocatedCount)
		availableIPs := 0
		if usableIPs > allocatedIPs {
			availableIPs = usableIPs - allocatedIPs
		}
		utilization := networkBlock.CalculateUtilization(allocatedIPs)

		summaries = append(summaries, &NetworkSummary{
			Network:      networkBlock,
			TotalIPs:     uint32(totalIPs),
			UsableIPs:    uint32(usableIPs),
			AllocatedIPs: uint32(allocatedIPs),
			AvailableIPs: uint32(availableIPs),
			SubnetCount:  uint32(subnetCount),
			Utilization:  utilization,
		})
	}

	return &ListNetworkOuput{
		Networks: summaries,
		Total:    int(totalCount),
	}, nil
}
