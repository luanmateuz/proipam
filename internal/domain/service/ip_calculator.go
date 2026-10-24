package service

import "github.com/luanmateuz/proipam/internal/domain/entity"

type IPCalculator struct{}

func NewIPCalculator() *IPCalculator {
	return &IPCalculator{}
}

type NetworkBlockStatistics struct {
	TotalIPs         uint32
	UsableIPs        uint32
	AllocatedIPs     uint32
	AvailableIPs     uint32
	SubnetCount      uint32
	Utilization      float64
	NetworkAddress   string
	BroadcastAddress string
}

func (c *IPCalculator) GetNetworkBlockStatistics(network *entity.Network, subnetCount int, allocations int) *NetworkBlockStatistics {
	if network == nil {
		return nil
	}

	totalIPs := network.GetTotalIPs()
	usableIPs := network.GetUsableIPs()
	allocatedIPs := allocations
	availableIPs := 0
	if usableIPs > allocatedIPs {
		availableIPs = usableIPs - allocatedIPs
	}
	utilization := network.CalculateUtilization(allocatedIPs)

	return &NetworkBlockStatistics{
		TotalIPs:         uint32(totalIPs),
		UsableIPs:        uint32(usableIPs),
		AllocatedIPs:     uint32(allocatedIPs),
		AvailableIPs:     uint32(availableIPs),
		SubnetCount:      uint32(subnetCount),
		Utilization:      utilization,
		NetworkAddress:   network.GetNetworkAddress(),
		BroadcastAddress: network.GetBroadcastAddress(),
	}
}

func (c *IPCalculator) CalculateNetworkBlockUtilization(networkBlock *entity.Network, subnet *entity.Subnet, allocations []*entity.IP) float64 {
	if networkBlock == nil {
		return 0.0
	}

	allocatedCount := len(allocations)
	return networkBlock.CalculateUtilization(allocatedCount)
}
