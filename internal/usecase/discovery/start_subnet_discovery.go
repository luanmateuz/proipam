package discovery

import (
	"context"
	"log/slog"
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/internal/usecase/audit"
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
	audit         *audit.Recorder
}

func NewStartSubnetDiscoveryUseCase(
	subnetRepo ports.SubnetRepository,
	discoveryRepo ports.DiscoveryRepository,
	discoverer ports.Discoverer,
	calculator *service.IPCalculator,
	registry *Registry,
	options Options,
	logger *slog.Logger,
	recorder *audit.Recorder,
) *StartSubnetDiscoveryUseCase {
	return &StartSubnetDiscoveryUseCase{
		subnetRepo:    subnetRepo,
		discoveryRepo: discoveryRepo,
		discoverer:    discoverer,
		calculator:    calculator,
		registry:      registry,
		options:       options,
		logger:        logger.With(slog.String("component", "discovery")),
		audit:         recorder,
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

	// Recorded after Begin, so a refused sweep records nothing. No sweep runs without
	// its start event.
	if err := uc.recordStart(ctx, subnet, len(addresses)); err != nil {
		uc.registry.Fail(subnet.ID, "failed to record the audit event")
		return nil, err
	}

	// WithoutCancel keeps the values of the request, such as the author of the events.
	go uc.sweep(context.WithoutCancel(ctx), subnet, addresses)

	return &StartSubnetDiscoveryOutput{
		Subnet: subnet,
		Scan:   scan,
	}, nil
}

func (uc *StartSubnetDiscoveryUseCase) discoverableAddresses(subnet *entity.Subnet) []string {
	enumerated := uc.calculator.EnumerateSubnetIPAddresses(subnet, 0, subnet.GetUsableIPs())
	addresses := make([]string, 0, len(enumerated))

	for _, address := range enumerated {
		addresses = append(addresses, address.IPAddress)
	}

	return addresses
}

func (uc *StartSubnetDiscoveryUseCase) sweep(ctx context.Context, subnet *entity.Subnet, addresses []string) {
	sweepCtx, cancel := context.WithTimeout(ctx, uc.sweepDeadline(len(addresses)))
	defer cancel()

	logger := uc.logger.With(slog.Int("subnet_id", subnet.ID))

	startedAt := time.Now()

	logger.LogAttrs(sweepCtx, slog.LevelInfo, "discovery sweep started",
		slog.Int("addresses", len(addresses)),
	)

	respondedIPs, err := uc.discoverAll(sweepCtx, logger, subnet.ID, addresses)
	if err == nil {
		err = uc.removeSilent(sweepCtx, logger, subnet.ID, addresses, respondedIPs)
	}
	duration := time.Since(startedAt)

	if err != nil {
		uc.registry.Fail(subnet.ID, err.Error())
	} else {
		uc.registry.Complete(subnet.ID)
		logger.LogAttrs(sweepCtx, slog.LevelInfo, "discovery sweep finished",
			slog.Int("addresses", len(addresses)),
			slog.Int("responded", len(respondedIPs)),
			slog.Duration("duration", duration.Round(time.Millisecond)),
		)
	}

	// ctx and not sweepCtx: the event is recorded even when the sweep ran out of time.
	uc.recordFinish(ctx, logger, subnet, len(addresses), respondedIPs, duration, err)
}

// discoverAll pings the addresses in batches and saves each batch. It returns the
// addresses that responded, including those of the batches saved before an error.
func (uc *StartSubnetDiscoveryUseCase) discoverAll(ctx context.Context, logger *slog.Logger, subnetID int, addresses []string) ([]string, error) {
	respondedIPs := make([]string, 0)

	batchSize := uc.options.BatchSize
	if batchSize < 1 {
		batchSize = len(addresses)
	}

	for start := 0; start < len(addresses); start += batchSize {
		end := min(start+batchSize, len(addresses))

		results, err := uc.discoverer.Discovery(ctx, addresses[start:end])
		if err != nil {
			logger.LogAttrs(ctx, slog.LevelError, "discovery sweep failed while discovering",
				slog.String("error", err.Error()),
			)
			return respondedIPs, err
		}

		discoveredAt := time.Now()
		var batchResponded []string

		ips := make([]*entity.IPDiscovery, 0, len(results))

		for _, result := range results {
			if result.Responded {
				batchResponded = append(batchResponded, result.IPAddress)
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
			logger.LogAttrs(ctx, slog.LevelError, "discovery sweep failed while saving",
				slog.String("error", err.Error()),
			)
			return respondedIPs, err
		}

		respondedIPs = append(respondedIPs, batchResponded...)
		uc.registry.Progress(subnetID, len(results), len(batchResponded))
		logger.LogAttrs(ctx, slog.LevelDebug, "discovery batch finished",
			slog.Int("discovered", len(results)),
			slog.Int("responded", len(batchResponded)),
		)
	}

	return respondedIPs, nil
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

func (uc *StartSubnetDiscoveryUseCase) removeSilent(ctx context.Context, logger *slog.Logger, subnetID int, addresses, respondedIPs []string) error {
	responded := make(map[string]struct{}, len(respondedIPs))
	for _, address := range respondedIPs {
		responded[address] = struct{}{}
	}

	silent := make([]string, 0, len(addresses))
	for _, address := range addresses {
		if _, ok := responded[address]; !ok {
			silent = append(silent, address)
		}
	}

	if err := uc.discoveryRepo.DeleteBySubnetIDAndIPAddresses(ctx, subnetID, silent); err != nil {
		logger.LogAttrs(ctx, slog.LevelError, "discovery sweep failed while removing the old results", slog.String("error", err.Error()))
		return err
	}

	return nil
}
