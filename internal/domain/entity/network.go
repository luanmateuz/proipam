package entity

import (
	"strings"
	"time"

	"github.com/luanmateuz/proipam/pkg/errors"
	"github.com/luanmateuz/proipam/pkg/iputil"
)

type Network struct {
	ID             int       `json:"id"`
	OrganizationID int       `json:"organizationId"`
	Network        string    `json:"network"` // Network Block
	CIDR           int       `json:"cidr"`
	Description    string    `json:"description"`
	Tags           []string  `json:"tags"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

func NewNetwork(organizationID int, networkBlock string, cidr int, description string, tags []string) (*Network, error) {
	network := &Network{
		OrganizationID: organizationID,
		Network:        strings.TrimSpace(networkBlock),
		CIDR:           cidr,
		Tags:           emptyTag(tags),
		Description:    strings.TrimSpace(description),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := network.Validate(); err != nil {
		return nil, err
	}

	return network, nil
}

func (n *Network) Update(description string, tags []string) error {
	n.Description = strings.TrimSpace(description)
	n.Tags = emptyTag(tags)
	n.UpdatedAt = time.Now()

	return n.Validate()
}

func (n *Network) Validate() error {
	// TODO: add network validate
	if n.OrganizationID <= 0 {
		return errors.NewValidationError("organization_id", "organization id is required")
	}

	if err := iputil.ValidateIPv4(n.Network); err != nil {
		return errors.NewValidationError("network", err.Error())
	}

	if err := iputil.ValidateManagedCIDR(n.CIDR); err != nil {
		return errors.NewValidationError("cidr", err.Error())
	}

	networkAddress := iputil.GetNetworkAddress(n.Network, n.CIDR)
	if n.Network != networkAddress {
		return errors.NewValidationError("network", "network address does not match CIDR boundary, should be "+networkAddress)
	}

	if len(n.Description) > 256 {
		return errors.NewValidationError("description", "network description must not exceed 256 characters")
	}

	if len(n.Tags) > 10 {
		return errors.NewValidationError("tags", "network must not have more than 10 tags")
	}

	for _, tag := range n.Tags {
		if len(tag) > 32 {
			return errors.NewValidationError("tags", "network tag must not exceed 32 characters")
		}
	}

	return nil
}

func (n *Network) ValidateNoOverlap(others []*Network) error {
	for _, other := range others {
		if other == nil {
			continue
		}

		if other.ID != 0 && other.ID == n.ID {
			continue
		}

		overlaps, err := iputil.RangesOverlap(n.Network, n.CIDR, other.Network, other.CIDR)
		if err != nil {
			return errors.NewValidationError("network", err.Error())
		}

		if overlaps {
			return errors.NewCoreRuleError("network_overlap", "network block "+n.GetCIDRNotation()+" overlaps the existing block "+other.GetCIDRNotation())
		}
	}
	return nil
}

func emptyTag(tags []string) []string {
	tagsFilter := []string{}
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		tagsFilter = append(tagsFilter, t)
	}

	return tagsFilter
}

func (n *Network) GetTotalIPs() int {
	return iputil.GetTotalIPs(n.CIDR)
}

func (n *Network) GetUsableIPs() int {
	return iputil.GetUsableIPs(n.CIDR)
}

// GetCIDRNotation returns the network block in CIDR notation (e.g., '10.0.0.0/8').
func (n *Network) GetCIDRNotation() string {
	return iputil.FormatCIDR(n.Network, n.CIDR)
}

// GetNetworkAddress returns the network address.
func (n *Network) GetNetworkAddress() string {
	return n.Network
}

// GetBroadcastAddress return the broadcast address.
func (n *Network) GetBroadcastAddress() string {
	return iputil.GetBroadcastAddress(n.Network, n.CIDR)
}

func (n *Network) CalculateUtilization(allocatedIPs int) float64 {
	usableIPs := n.GetUsableIPs()
	return iputil.CalculateUtilization(allocatedIPs, usableIPs)
}
