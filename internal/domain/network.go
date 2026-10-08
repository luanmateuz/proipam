package domain

import (
	"time"

	"github.com/luanmateuz/proipam/pkg/errors"
	"github.com/luanmateuz/proipam/pkg/iputil"
)

type Network struct {
	ID             int
	OrganizationID int
	Network        string // Network Block
	CIDR           int
	Description    string
	Tags           []string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func NewNetwork(organizationID int, network_block string, cidr int, description string, tags []string) (*Network, error) {
	network := &Network{
		OrganizationID: organizationID,
		Network:        network_block,
		CIDR:           cidr,
		Tags:           tags,
		Description:    description,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := network.Validate(); err != nil {
		return nil, err
	}

	return network, nil
}

func (n *Network) Update(description string, tags []string) {
	n.Description = description
	n.Tags = tags
	n.UpdatedAt = time.Now()
}

func (n *Network) Validate() error {
	// TODO: add network validate
	if n.OrganizationID <= 0 {
		return errors.NewValidationError("organization_id", "organization id is required")
	}

	if err := iputil.ValidateIPv4(n.Network); err != nil {
		return errors.NewValidationError("network", err.Error())
	}

	if err := iputil.ValidateCIRD(n.CIDR); err != nil {
		return errors.NewValidationError("cidr", err.Error())
	}

	// networkAddress := iputil.GetNetworkAddress(n.Network, n.CIDR)
	// if n.Network != networkAddress {
	// 	return errors.NewValidationError("network", "network address does not match CIDR boundary, should be "+networkAddress)
	//
	// }

	return nil
}

// GetCIDRNotation returns the network block in CIDR notation (e.g., '10.0.0.0/8')
func (n *Network) GetCIDRNotation() string {
	return iputil.FormatCIDR(n.Network, n.CIDR)
}

// GetNetworkAddress returns the network address
func (n *Network) GetNetworkAddress() string {
	return n.Network
}

// GetBroadcastAddress return the broadcast address
func (n *Network) GetBroadcastAddress() string {
	return "255.255.255.255"
}
