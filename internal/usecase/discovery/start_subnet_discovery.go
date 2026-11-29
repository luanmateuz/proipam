package discovery

import (
	"context"
	"log/slog"
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/pkg/errors"
)

type StartSubnetDiscoveryInput struct {
	SubnetID int
}

type StartSubnetDiscoveryOutput struct {
	Subnet *entity.Subnet
	Scan   *Scan
}

type Options struct {
	Enabled          bool
	MaxAddresses     int
	BatchSize        int
	DiscoveryTimeout time.Duration
}

type StartSubnetDiscoveryUseCase struct {
	subnetRepo    ports.SubnetRepository
	discoveryRepo ports.DiscoveryRepository
	discoverer    ports.Discoverer
	calculator    *service.IPCalculator
	registry      *Registry
	options       Options
	logger        *slog.Logger
}

func NewStartSubnetDiscoveryUseCase(
	subnetRepo ports.SubnetRepository,
	discoveryRepo ports.DiscoveryRepository,
	discoverer ports.Discoverer,
	calculator *service.IPCalculator,
	registry *Registry,
	options Options,
	logger *slog.Logger,
) *StartSubnetDiscoveryUseCase {
	return &StartSubnetDiscoveryUseCase{
		subnetRepo:    subnetRepo,
		discoveryRepo: discoveryRepo,
		discoverer:    discoverer,
		calculator:    calculator,
		registry:      registry,
		options:       options,
		logger:        logger.With(slog.String("component", "discovery")),
	}
}

func (uc *StartSubnetDiscoveryUseCase) Execute(ctx context.Context, input StartSubnetDiscoveryInput) (*StartSubnetDiscoveryOutput, error) {
	if !uc.options.Enabled {
		return nil, errors.NewCoreRuleError("discovery_disabled", "discovery is disabled, enable it with discovery.enabled")
	}

	subnet, err := uc.subnetRepo.FindByID(ctx, input.SubnetID)
	if err != nil {
		return nil, err
	}

	discoverable := subnet.GetUsableIPs()

	if discoverable == 0 {
		return nil, errors.NewCoreRuleError("nothing_to_discovery", "subnet has no usable address to descover")
	}

	if discoverable > uc.options.MaxAddresses {
		return nil, errors.NewCoreRuleError("subnet_too_large", "subnet has more addresses than discovery.max_addresses allows")
	}

	addresses := uc.discoverableAddresses(subnet)

	scan, accepted := uc.registry.Begin(subnet.ID, len(addresses))
	if !accepted {
		return nil, errors.NewConflictError("discovery", "a discovery sweep is already running for this subnet")
	}

	go uc.sweep(context.WithoutCancel(ctx), subnet.ID, addresses)

	return &StartSubnetDiscoveryOutput{
		Subnet: subnet,
		Scan:   scan,
	}, nil
}

func (uc *StartSubnetDiscoveryUseCase) discoverableAddresses(subnet *entity.Subnet) []string {
	total := subnet.GetTotalIPs()

	enumerated := uc.calculator.EnumerateSubnetIPAddresses(subnet, 0, total)
	addresses := make([]string, 0, len(enumerated))

	for _, address := range enumerated {
		addresses = append(addresses, address.IPAddress)
	}

	return addresses
}

func (uc *StartSubnetDiscoveryUseCase) sweep(ctx context.Context, subnetID int, addresses []string) {
	ctx, cancel := context.WithTimeout(ctx, uc.sweepDeadline(len(addresses)))
	defer cancel()

	logger := uc.logger.With(slog.Int("subnet_id", subnetID))

	startedAt := time.Now()
	totalResponded := 0

	logger.LogAttrs(ctx, slog.LevelInfo, "discovery sweep started", slog.Int("addresses", len(addresses)))

	batchSize := uc.options.BatchSize
	if batchSize < 1 {
		batchSize = len(addresses)
	}

	for start := 0; start < len(addresses); start += batchSize {
		end := min(start+batchSize, len(addresses))

		results, err := uc.discoverer.Discovery(ctx, addresses[start:end])
		if err != nil {
			uc.registry.Fail(subnetID, err.Error())
			logger.LogAttrs(ctx, slog.LevelError, "discovery sweep failed while discovering", slog.String("error", err.Error()))
			return
		}

		discoveredAt := time.Now()
		responded := 0

		ips := make([]*entity.IPDiscovery, 0, len(results))

		for _, result := range results {
			if result.Responded {
				responded++
			}

			ips = append(ips, &entity.IPDiscovery{
				SubnetID:     subnetID,
				IPAddress:    result.IPAddress,
				Responded:    result.Responded,
				RTT:          result.RTT,
				DiscoveredAt: discoveredAt,
			})
		}

		if err := uc.discoveryRepo.InsertDiscovery(ctx, ips); err != nil {
			uc.registry.Fail(subnetID, err.Error())
			logger.LogAttrs(ctx, slog.LevelError, "discovery sweep failed while saving", slog.String("error", err.Error()))
			return
		}

		totalResponded += responded
		uc.registry.Progress(subnetID, len(results), responded)
		logger.LogAttrs(ctx, slog.LevelDebug, "discovery batch finished", slog.Int("discovered", len(results)), slog.Int("responded", responded))
	}

	uc.registry.Complete(subnetID)
	logger.LogAttrs(ctx, slog.LevelInfo, "discovery sweep finished", slog.Int("addresses", len(addresses)), slog.Int("responded", totalResponded), slog.Duration("duration", time.Since(startedAt).Round(time.Millisecond)))
}

func (uc *StartSubnetDiscoveryUseCase) sweepDeadline(addressCount int) time.Duration {
	batchSize := uc.options.BatchSize
	if batchSize < 1 {
		batchSize = addressCount
	}

	discoveryTimeout := uc.options.DiscoveryTimeout
	if discoveryTimeout <= 0 {
		discoveryTimeout = 2 * time.Second
	}

	batches := (addressCount + batchSize - 1) / batchSize

	return time.Duration(batches)*discoveryTimeout*2 + 30*time.Second
}
