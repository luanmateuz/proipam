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

func (c *IPCalculator) GetNetworkBlockStatistics(network *entity.Network, subnetCount, allocations int) *NetworkBlockStatistics {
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

type SubnetStatistics struct {
	TotalIPs         uint32
	UsableIPs        uint32
	AllocatedIPs     uint32
	AvailableIPs     uint32
	ReservedIPs      uint32
	AssignedIPs      uint32
	SubnetCount      uint32
	Utilization      float64
	NetworkAddress   string
	BroadcastAddress string
	FirstUsableIP    string
	LastUsableIP     string
}

func (c *IPCalculator) GetSubnetStatistics(subnet *entity.Subnet) *SubnetStatistics {
	if subnet == nil {
		return nil
	}

	totalIPs := subnet.GetTotalIPs()
	usableIPs := subnet.GetUsableIPs()
	// TODO: Implement allocated ip count
	allocatedIPs := 1
	availableIPs := uint32(0)

	if usableIPs > allocatedIPs {
		availableIPs = uint32(usableIPs) - uint32(allocatedIPs)
	}

	utilization := subnet.CalculateUtilization(allocatedIPs)

	// TODO: Count reserved and assigned ips
	reservedCount := uint32(1)
	assignedCount := uint32(1)

	return &SubnetStatistics{
		TotalIPs:         uint32(totalIPs),
		UsableIPs:        uint32(usableIPs),
		AllocatedIPs:     uint32(allocatedIPs),
		AvailableIPs:     availableIPs,
		ReservedIPs:      reservedCount,
		AssignedIPs:      assignedCount,
		Utilization:      utilization,
		NetworkAddress:   subnet.GetNetworkAddress(),
		BroadcastAddress: subnet.GetBroadcastAddress(),
		FirstUsableIP:    subnet.GetFirstUsableIP(),
		LastUsableIP:     subnet.GetLastUsableIP(),
	}
}

func (c *IPCalculator) ValidateIPAllocationInSubnet(allocation *entity.IP, subnet *entity.Subnet) error {
	if err := allocation.ValidateWithinSubnet(subnet); err != nil {
		return err
	}

	if err := allocation.IsNotReservedAddress(subnet); err != nil {
		return err
	}

	return nil
}
