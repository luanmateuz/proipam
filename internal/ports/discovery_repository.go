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
}

type DiscoverySummary struct {
	DiscoveredCount  int
	RespondedCount   int
	LastDiscoveredAt *time.Time
}
