package entity

import (
	"strings"
	"time"

	"github.com/luanmateuz/proipam/pkg/errors"
	"github.com/luanmateuz/proipam/pkg/iputil"
)

type Subnet struct {
	ID          int       `json:"id"`
	NetworkID   int       `json:"networkId"` // Network Block ID
	Name        string    `json:"name"`
	Network     string    `json:"network"`
	CIDR        int       `json:"cidr"`
	VlanID      *int      `json:"vlanId"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func NewSubnet(networkID int, name, network string, cidr int, vlanID *int, description string) (*Subnet, error) {
	subnet := &Subnet{
		NetworkID:   networkID,
		Name:        strings.TrimSpace(name),
		Network:     strings.TrimSpace(network),
		CIDR:        cidr,
		VlanID:      vlanID,
		Description: strings.TrimSpace(description),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := subnet.Validate(); err != nil {
		return nil, err
	}

	subnet.Network = iputil.GetNetworkAddress(subnet.Network, cidr)

	return subnet, nil
}

func (s *Subnet) Update(name, description string, vlanID *int) error {
	s.Name = strings.TrimSpace(name)
	s.Description = strings.TrimSpace(description)
	s.VlanID = vlanID
	s.UpdatedAt = time.Now()

	return s.Validate()
}

func (s *Subnet) Validate() error {
	if s.NetworkID <= 0 {
		return errors.NewValidationError("networkId", "subnet network block is required")
	}

	if err := iputil.ValidateIPv4(s.Network); err != nil {
		return errors.NewValidationError("network", err.Error())
	}

	if err := iputil.ValidateManagedCIDR(s.CIDR); err != nil {
		return errors.NewValidationError("cidr", err.Error())
	}

	if s.Name == "" {
		return errors.NewValidationError("name", "subnet name is required")
	}
	if len(s.Name) < 2 {
		return errors.NewValidationError("name", "subnet name must be at least 2 characters")
	}
	if len(s.Name) > 64 {
		return errors.NewValidationError("name", "subnet name must not exceed 64 characters")
	}

	if len(s.Description) > 256 {
		return errors.NewValidationError("description", "subnet description must not exceed 256 characters")
	}

	networkAddr := iputil.GetNetworkAddress(s.Network, s.CIDR)
	if s.Network != networkAddr {
		return errors.NewValidationError("network", "subnet network address does not match cidr boundary, should be "+networkAddr)
	}

	if s.VlanID != nil {
		if *s.VlanID < 1 || *s.VlanID > 4094 {
			return errors.NewValidationError("vlanId", "subnet vlan id must be between 1 and 4094")
		}
	}

	return nil
}

func (s *Subnet) ValidateWithinNetworkBlock(networkBlock *Network) error {
	if networkBlock == nil {
		return errors.NewValidationError("network", "network block is required")
	}

	if s.NetworkID != networkBlock.ID {
		return errors.NewValidationError("networkId", "subnet does not belong to this network block")
	}

	contains, err := iputil.IsSubnetWithinNetworkBlock(s.Network, s.CIDR, networkBlock.Network, networkBlock.CIDR)
	if err != nil {
		return errors.NewValidationError("network", err.Error())
	}

	if !contains {
		return errors.NewCoreRuleError("subnet_containment", "subnet is not within the parent network block boundaries")
	}

	return nil
}

func (s *Subnet) ValidateNoOverlap(others []*Subnet) error {
	for _, other := range others {
		if other == nil {
			continue
		}

		if other.ID != 0 && other.ID == s.ID {
			continue
		}

		overlaps, err := iputil.RangesOverlap(s.Network, s.CIDR, other.Network, other.CIDR)
		if err != nil {
			return errors.NewValidationError("network", err.Error())
		}

		if overlaps {
			return errors.NewCoreRuleError("subnet_overlap", "subnet "+s.GetCIDRNotation()+" overlaps the existing subnet "+other.GetCIDRNotation())
		}
	}

	return nil
}

// GetCIDRNotation returns the subnet in CIDR notation (e.g., '10.0.0.0/8').
func (s *Subnet) GetCIDRNotation() string {
	return iputil.FormatCIDR(s.Network, s.CIDR)
}

func (s *Subnet) GetTotalIPs() int {
	return iputil.GetTotalIPs(s.CIDR)
}

func (s *Subnet) GetUsableIPs() int {
	return iputil.GetUsableIPs(s.CIDR)
}

func (s *Subnet) GetFirstUsableIP() string {
	return iputil.GetFirstUsableIP(s.Network, s.CIDR)
}

func (s *Subnet) GetLastUsableIP() string {
	return iputil.GetLastUsableIP(s.Network, s.CIDR)
}

func (s *Subnet) GetNetworkAddress() string {
	return s.Network
}

func (s *Subnet) GetBroadcastAddress() string {
	return iputil.GetBroadcastAddress(s.Network, s.CIDR)
}

func (s *Subnet) ContainsIP(ip string) (bool, error) {
	return iputil.IsIPInRange(ip, s.Network, s.CIDR)
}

func (s *Subnet) IsReserved(ip string) bool {
	if iputil.ValidateIPv4(ip) != nil {
		return false
	}

	value := iputil.IPToUint32(ip)

	return value == iputil.IPToUint32(s.GetNetworkAddress()) || value == iputil.IPToUint32(s.GetBroadcastAddress())
}

func (s *Subnet) CalculateUtilization(allocatedIPs int) float64 {
	usableIPs := s.GetUsableIPs()
	return iputil.CalculateUtilization(allocatedIPs, usableIPs)
}
