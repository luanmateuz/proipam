package ports

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
)

type SubnetRepository interface {
	// Create saves a new subnet to the repository
	// Returns error if subnet with same network/CIDR already exits in the network block
	Create(ctx context.Context, subnet *entity.Subnet) error

	// FindAll retreives all subnets
	// Return empty slice if no subnets exists
	FindAll(ctx context.Context) ([]*entity.Subnet, error)

	// FindAllWithPagination retrieves all subnets with pagination
	// Returns subnets slice and total count
	FindAllWithPagination(ctx context.Context, limit, offset int) ([]*entity.Subnet, int64, error)

	// FindByID retrieves a subnet by its ID
	// Returns NotFoundError if subnet not exits
	FindByID(ctx context.Context, id int) (*entity.Subnet, error)

	// FindByNetworkBlockID retrives all subnets belonging to a specific network block
	// Returns a empty slice if no subnets exists for the network block
	FindByNetworkBlockID(ctx context.Context, networkID int) ([]*entity.Subnet, error)

	// FindByNetworkIDWithPagination retrieves subnets for a specific network with pagination
	// Returns subnets slice and total count for the network
	FindByNetworkIDWithPagination(ctx context.Context, networkID, limit, offset int) ([]*entity.Subnet, int64, error)

	// Update updates an existing subnet in the repository
	// Returns NotFoundError if subnet doesn't exist
	Update(ctx context.Context, network *entity.Subnet) error

	// Delete removes a subnet
	// Returns NotFoundError if subnet doesn't exists
	Delete(ctx context.Context, id int) error

	// CountIPs returns the number of ip addresses allocated in a subnet
	// Used to enforce core rule: subnets with allocations cannot be deleted
	CountIPs(ctx context.Context, subnetID int) (int64, error)

	// ExistsByNetworkCIDR checks if a subnet with the given network and CIDR exists for an network block
	// Returns true if subnet already exists
	ExistsByNetworkCIDR(ctx context.Context, networkID int, network string, cidr int) (bool, error)
}
