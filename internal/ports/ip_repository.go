package ports

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
)

type IPAllocationCounts struct {
	Assigned int
	Reserved int
}

type IPRepository interface {
	// Create saves a new IP allocation to the repository
	// Returns error if IP is already allocated in the subnet
	Create(ctx context.Context, ip *entity.IP) error

	// Update updates an existing IP allocation in the repository
	// Returns NotFoundError if allocaction doesnt exists
	Update(ctx context.Context, ip *entity.IP) error

	// Delete removes an IP allocation from the repository (release IP)
	// Returns NotFoundError if allocation doesnt exists
	Delete(ctx context.Context, id int) error

	// FindByID retrieves an IP allocation by its ID
	// Returns  NotFoundError if allocation doesnt exists
	FindByID(ctx context.Context, id int) (*entity.IP, error)

	// FindBySubnetID retrives all IP allocations for specific subnet
	// Returns empty slice if no allocations exists
	FindBySubnetID(ctx context.Context, subnetID, limit, offset int) ([]*entity.IP, int64, error)

	// FindBySubnetIDAndIPAddresses retrieves the allocations matching the given ip addresses within a subnet
	// Used to resolve one page of the ip address space without loading ever ip allocation of the subnet
	// Retunrs an empty slice if none of the ip addresses is allocated
	FindBySubnetIDAndIPAddresses(ctx context.Context, subnetID int, ipAddresses []string) ([]*entity.IP, error)

	// FindAll retrives all IP allocations from the repository
	// Returns empty slice if no allocations exists
	FindAll(ctx context.Context, limit, offset int) ([]*entity.IP, int64, error)

	// ExistsInSubnet checks if an IP address is already allocated in a subnet
	// Used to prevent duplicate IP allocations
	ExistsInSubnet(ctx context.Context, subnetID int, ipAddress string) (bool, error)

	// CountByNetworkBlockID counts the number of allocaations acrros all subnets in a network block
	// Used for network block utilization calculations
	CountByNetworkBlockID(ctx context.Context, networkID int) (int64, error)

	// CountByStatusForSubnetIDs counts the ips allocations of each given subnet, grouped by status
	// Resolves a whole page of subnets in a single query, so it serves both the detail and the list use cases
	// Subnets with no allocations are absent from the map, and an empty map is returned for an empty input
	CountByStatusForSubnetIDs(ctx context.Context, subnetIDs []int) (map[int]IPAllocationCounts, error)
}
