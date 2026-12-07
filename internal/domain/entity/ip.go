package entity

import (
	"strings"
	"time"

	"github.com/luanmateuz/proipam/pkg/errors"
	"github.com/luanmateuz/proipam/pkg/iputil"
)

type AllocationStatus string

const (
	StatusAssigned  AllocationStatus = "assigned"
	StatusReserved  AllocationStatus = "reserved"
	StatusAvailable AllocationStatus = "available"
)

func (s AllocationStatus) IsValid() bool {
	return s == StatusAssigned || s == StatusReserved
}

// IP represents an allocated IPv4 address.
type IP struct {
	ID         int              `json:"id"`
	SubnetID   int              `json:"subnetId"`
	IPAddress  string           `json:"ipAddress"`
	MACAddress string           `json:"macAddress"`
	Status     AllocationStatus `json:"status"`
	Hostname   string           `json:"hostname"`
	Note       string           `json:"note"`
	CreatedAt  time.Time        `json:"createdAt"`
	UpdatedAt  time.Time        `json:"updatedAt"`
}

// NewIP creates a new IP allocation.
func NewIP(subnetID int, ipAddress, macAddress string, status AllocationStatus, hostname, note string) (*IP, error) {
	ip := &IP{
		SubnetID:   subnetID,
		IPAddress:  strings.TrimSpace(ipAddress),
		MACAddress: strings.TrimSpace(macAddress),
		Status:     status,
		Hostname:   strings.TrimSpace(hostname),
		Note:       strings.TrimSpace(note),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := ip.Validate(); err != nil {
		return nil, err
	}

	return ip, nil
}

func (ip *IP) Update(ipAddress, macAddress string, status AllocationStatus, hostname, note string) error {
	ip.IPAddress = strings.TrimSpace(ipAddress)
	ip.MACAddress = strings.TrimSpace(macAddress)
	ip.Status = status
	ip.Hostname = strings.TrimSpace(hostname)
	ip.Note = strings.TrimSpace(note)
	ip.UpdatedAt = time.Now()

	return ip.Validate()
}

// Validate validates the IP allocation.
func (ip *IP) Validate() error {
	if ip.SubnetID <= 0 {
		return errors.NewValidationError("subnetID", "subnet ID is required")
	}

	if err := iputil.ValidateIPv4(ip.IPAddress); err != nil {
		return errors.NewValidationError("ipAddress", err.Error())
	}

	if ip.Hostname == "" {
		return errors.NewValidationError("hostname", "hostname required")
	}

	if len(ip.Hostname) > 32 {
		return errors.NewValidationError("hostname", "hostname must not exceed 32 characters")
	}

	if len(ip.MACAddress) > 17 {
		return errors.NewValidationError("macAddress", "mac address must not exceed 17 characters")
	}

	if len(ip.Note) > 128 {
		return errors.NewValidationError("note", "note must not exceed 128 characters")
	}

	if !ip.Status.IsValid() {
		return errors.NewValidationError("status", "status must be 'assigned' or 'reserved'")
	}

	return nil
}

// ValidateWithinSubnet validates that this IP is within the given subnet.
func (ip *IP) ValidateWithinSubnet(subnet *Subnet) error {
	if subnet == nil {
		return errors.NewValidationError("subnet", "subnet is required")
	}

	if ip.SubnetID != subnet.ID {
		return errors.NewValidationError("subnetId", "allocation does not belong to this subnet")
	}

	// Check if IP is within subnet range
	contains, err := subnet.ContainsIP(ip.IPAddress)
	if err != nil {
		return errors.NewValidationError("ipAddress", err.Error())
	}

	if !contains {
		return errors.NewCoreRuleError("ip_containment", "ip aaddress is not within the subnet range")
	}

	return nil
}

// IsNotReservedAddress validates that the IP is not the network or broadcast address.
func (ip *IP) IsNotReservedAddress(subnet *Subnet) error {
	if subnet == nil {
		return errors.NewValidationError("subnet", "subnet is required")
	}

	isReserved := subnet.IsReserved(ip.IPAddress)
	if isReserved {
		return errors.NewCoreRuleError("reserved_address", "cannot allocate network or broadcast address")
	}

	return nil
}

// IsAssigned returns true if the allocations status is assigned.
func (ip *IP) IsAssigned() bool {
	return ip.Status == StatusAssigned
}

// IsReserved returns true if the allocations status is reserved.
func (ip *IP) IsReserved() bool {
	return ip.Status == StatusReserved
}
