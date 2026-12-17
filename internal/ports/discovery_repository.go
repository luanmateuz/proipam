package ports

import (
	"context"
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
)

type DiscoveryRepository interface {
	InsertDiscovery(ctx context.Context, ips []*entity.IPDiscovery) error

	FindBySubnetIDAndIPAddresses(ctx context.Context, subnetID int, ipAddresses []string) (map[string]*entity.IPDiscovery, error)

	SubnetSummary(ctx context.Context, subnetID int) (DiscoverySummary, error)

	DeleteBySubnetID(ctx context.Context, subnetID int) error

	DeleteBySubnetIDAndIPAddresses(ctx context.Context, subnetID int, ipAddresses []string) error

	// CountUnmanagedBySubnet counts, for each subnet, the addresses that responded and have
	// no allocation. Subnets without unmanaged addresses are absent from the map.
	CountUnmanagedBySubnet(ctx context.Context) (map[int]int, error)
}

type DiscoverySummary struct {
	DiscoveredCount  int
	RespondedCount   int
	LastDiscoveredAt *time.Time
}
