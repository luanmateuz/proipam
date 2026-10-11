package domain

import (
	"time"

	"github.com/luanmateuz/proipam/pkg/errors"
	"github.com/luanmateuz/proipam/pkg/iputil"
)

type AllocationStatus string

const (
	StatusAssigned AllocationStatus = "assigned"
	StatusReserved AllocationStatus = "reserved"
	// Available
)

func (s AllocationStatus) IsValid() bool {
	return s == StatusAssigned || s == StatusReserved
}

// IP represents an allocated IPv4 address
type IP struct {
	ID         int
	SubnetID   int
	IPAddress  string
	MACAddress string
	Status     AllocationStatus
	Hostname   string
	Note       string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func NewIP(subnetID int, ipAddress, macAddress string, status AllocationStatus, hostname, note string) (*IP, error) {
	ip := &IP{
		SubnetID:   subnetID,
		IPAddress:  ipAddress,
		MACAddress: macAddress,
		Status:     status,
		Hostname:   hostname,
		Note:       note,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := ip.Validate(); err != nil {
		return nil, err
	}

	return ip, nil
}

func (ip IP) Validate() error {
	if ip.SubnetID <= 0 {
		return errors.NewValidationError("subnetID", "subnet ID is required")
	}

	if err := iputil.ValidateIPv4(ip.IPAddress); err != nil {
		errors.NewValidationError("ipAddress", err.Error())
	}

	if ip.Hostname == "" {
		return errors.NewValidationError("hostname", "hostname required")
	}

	if len(ip.Hostname) > 32 {
		return errors.NewValidationError("hostname", "hostname must not exceed 32 characters")
	}

	if len(ip.MACAddress) > 12 {
		return errors.NewValidationError("macAddress", "mac address must not exceed 12 characters")
	}

	if len(ip.Note) > 128 {
		return errors.NewValidationError("note", "note must not exceed 128 characters")
	}

	if !ip.Status.IsValid() {
		return errors.NewValidationError("status", "status must be 'assigned' or 'reserved'")
	}

	return nil
}

// IsAssigned returns true if the allocations status is assigned
func (ip *IP) IsAssigned() bool {
	return ip.Status == StatusAssigned
}

// IsReserved returns true if the allocations status is reserved
func (ip *IP) IsReserved() bool {
	return ip.Status == StatusReserved
}
