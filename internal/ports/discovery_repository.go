package ports

import (
	"context"
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
)

type DiscoveryRepository interface {
	SaveProbes(ctx context.Context, probes []*entity.AddressProbe) error

	FindBySubnetIDAndIPAddresses(ctx context.Context, subnetID int, ipAddresses []string) (map[string]*entity.AddressProbe, error)

	SubnetSummary(ctx context.Context, subnetID int) (DiscoverySummary, error)

	DeleteBySubnetID(ctx context.Context, subnetID int) error
}

type DiscoverySummary struct {
	ProbedCount    int
	RespondedCount int
	LastProbedAt   *time.Time
}
