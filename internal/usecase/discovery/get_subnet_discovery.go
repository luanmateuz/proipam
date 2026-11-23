package discovery

import (
	"context"
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
)

type GetSubnetDiscoveryInput struct {
	SubnetID int
}

type GetSubnetDiscoveryOutput struct {
	Subnet           *entity.Subnet
	Scan             *Scan
	DiscoveredCount  int
	RespondedCount   int
	LastDiscoveredAt *time.Time
	Enabled          bool
}

type GetSubnetDiscoveryUseCase struct {
	subnetRepo    ports.SubnetRepository
	discoveryRepo ports.DiscoveryRepository
	registry      *Registry
	enabled       bool
}

func NewGetSubnetDiscoveryUseCase(
	subnetRepo ports.SubnetRepository,
	discoveryRepo ports.DiscoveryRepository,
	registry *Registry,
	enabled bool,
) *GetSubnetDiscoveryUseCase {
	return &GetSubnetDiscoveryUseCase{
		subnetRepo:    subnetRepo,
		discoveryRepo: discoveryRepo,
		registry:      registry,
		enabled:       enabled,
	}
}

func (uc *GetSubnetDiscoveryUseCase) Execute(ctx context.Context, input GetSubnetDiscoveryInput) (*GetSubnetDiscoveryOutput, error) {
	subnet, err := uc.subnetRepo.FindByID(ctx, input.SubnetID)
	if err != nil {
		return nil, err
	}

	summary, err := uc.discoveryRepo.SubnetSummary(ctx, subnet.ID)
	if err != nil {
		return nil, err
	}

	return &GetSubnetDiscoveryOutput{
		Subnet:           subnet,
		Scan:             uc.registry.Get(subnet.ID),
		DiscoveredCount:  summary.DiscoveredCount,
		RespondedCount:   summary.RespondedCount,
		LastDiscoveredAt: summary.LastDiscoveredAt,
		Enabled:          uc.enabled,
	}, nil
}
