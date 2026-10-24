package service

import "github.com/luanmateuz/proipam/internal/domain/entity"

type IPCalculator struct{}

func NewIPCalculator() *IPCalculator {
	return &IPCalculator{}
}

func (c *IPCalculator) CalculateNetworkBlockUtilization(networkBlock *entity.Network, subnet *entity.Subnet, allocations []*entity.IP) float64 {
	if networkBlock == nil {
		return 0.0
	}

	allocatedCount := len(allocations)
	return networkBlock.CalculateUtilization(allocatedCount)
}
