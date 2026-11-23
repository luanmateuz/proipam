package service

import (
	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/pkg/iputil"
)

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

type SubnetIPAddress struct {
	IPAddress  string
	Status     entity.AllocationStatus
	Allocation *entity.IP
	Discovery  *entity.IPDiscovery
}

func (a SubnetIPAddress) Unmanaged() bool {
	return a.Allocation == nil && a.Status == entity.StatusAvailable && a.Discovery != nil && a.Discovery.Responded
}

func (c *IPCalculator) EnumerateSubnetIPAddresses(subnet *entity.Subnet, offset, limit int) []SubnetIPAddress {
	if subnet == nil || limit <= 0 || offset < 0 {
		return []SubnetIPAddress{}
	}

	totalIPs := subnet.GetTotalIPs()
	if offset >= totalIPs {
		return []SubnetIPAddress{}
	}

	end := min(offset+limit, totalIPs)

	base := iputil.IPToUint32(subnet.GetNetworkAddress())
	lastOffset := totalIPs - 1

	ipAddresses := make([]SubnetIPAddress, 0, end-offset)
	for index := offset; index < end; index++ {
		switch index {
		case 0:
			// "network address"
			continue
		case lastOffset:
			// "broadcast address"
			continue
		}

		ipAddresses = append(ipAddresses, SubnetIPAddress{
			IPAddress: iputil.Uint32ToIP(base + uint32(index)),
			Status:    entity.StatusAvailable,
		})
	}

	return ipAddresses
}

func (c *IPCalculator) ApplyIPAllocations(ipAddresses []SubnetIPAddress, allocations []*entity.IP) []SubnetIPAddress {
	if len(ipAddresses) == 0 || len(allocations) == 0 {
		return ipAddresses
	}

	byIPAddress := make(map[string]*entity.IP, len(allocations))
	for _, allocation := range allocations {
		byIPAddress[allocation.IPAddress] = allocation
	}

	for index := range ipAddresses {
		allocation, found := byIPAddress[ipAddresses[index].IPAddress]
		if !found {
			continue
		}

		ipAddresses[index].Allocation = allocation

		if allocation.IsAssigned() {
			ipAddresses[index].Status = entity.StatusAssigned
		} else {
			ipAddresses[index].Status = entity.StatusReserved
		}
	}

	return ipAddresses
}

func (c *IPCalculator) ApplyIPDiscovery(ipAddresses []SubnetIPAddress, discovered map[string]*entity.IPDiscovery) []SubnetIPAddress {
	if len(ipAddresses) == 0 || len(discovered) == 0 {
		return ipAddresses
	}

	for index := range ipAddresses {
		if d, found := discovered[ipAddresses[index].IPAddress]; found {
			ipAddresses[index].Discovery = d
		}
	}

	return ipAddresses
}
