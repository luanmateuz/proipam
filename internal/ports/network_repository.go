package ports

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
)

type NetworkRepository interface {
	// Create saves a new network block to the repository
	// Returns error if network block if same network/CIDR already exists
	Create(ctx context.Context, network *entity.Network) error

	// FindByID retrieves a network block by its ID
	// Returns NotFoundError if network blocks not exits
	FindByID(ctx context.Context, id int) (*entity.Network, error)

	// FindAll retrieves all networks blocks with pagination
	// Returns empty slice if no network blocks exists
	FindAll(ctx context.Context, limit, offset int) ([]*entity.Network, int64, error)

	// FindByOrganizationID retrieves every network block of an organization
	// Used to enforce core rule: blocks of the same organization must not overlap
	// Returns an empty slice if the organization has no network blocks
	FindByOrganizationID(ctx context.Context, organizationID int) ([]*entity.Network, error)

	// Update updates an existing block in the repository
	// Returns NotFoundError if block doesn't exist
	Update(ctx context.Context, network *entity.Network) error

	// Delete removes a networks blocks
	// Returns NotFoundError if network block doesn't exists
	Delete(ctx context.Context, id int) error

	// CountSubnets returns the number of subnets in a network block
	// Used to enforce core rule: network blocks with subnets cannot be deleted
	CountSubnets(ctx context.Context, blockID int) (int64, error)

	// ExistsByNetworkCIDR checks if a network block with the given network and CIDR exists for an organization
	// Returns true if network block already exists
	ExistsByNetworkCIDR(ctx context.Context, organizationID int, network string, cidr int) (bool, error)
}
