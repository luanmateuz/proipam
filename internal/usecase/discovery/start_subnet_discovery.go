package discovery

import (
	"context"
	"log"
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
}

func NewStartSubnetDiscoveryUseCase(
	subnetRepo ports.SubnetRepository,
	discoveryRepo ports.DiscoveryRepository,
	discoverer ports.Discoverer,
	calculator *service.IPCalculator,
	registry *Registry,
	options Options,
) *StartSubnetDiscoveryUseCase {
	return &StartSubnetDiscoveryUseCase{
		subnetRepo:    subnetRepo,
		discoveryRepo: discoveryRepo,
		discoverer:    discoverer,
		calculator:    calculator,
		registry:      registry,
		options:       options,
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

	addresses, err := uc.discoverableAddresses(subnet)
	if err != nil {
		return nil, err
	}

	if len(addresses) == 0 {
		return nil, errors.NewCoreRuleError("nothing_to_discovery", "subnet has no usable address to descovery")
	}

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

func (uc *StartSubnetDiscoveryUseCase) discoverableAddresses(subnet *entity.Subnet) ([]string, error) {
	total := subnet.GetTotalIPs()

	if total-2 > uc.options.MaxAddresses {
		return nil, errors.NewCoreRuleError("subnet_too_long", "subnet has more addresses than discovery.max_addresses allows")
	}

	enumerated := uc.calculator.EnumerateSubnetIPAddresses(subnet, 0, total)
	addresses := make([]string, 0, len(enumerated))

	for _, address := range enumerated {
		addresses = append(addresses, address.IPAddress)
	}

	return addresses, nil
}

func (uc *StartSubnetDiscoveryUseCase) sweep(ctx context.Context, subnetID int, addresses []string) {
	ctx, cancel := context.WithTimeout(ctx, uc.sweepDeadline(len(addresses)))
	defer cancel()
	log.Println("discovery trigged")

	batchSize := uc.options.BatchSize
	if batchSize < 1 {
		batchSize = len(addresses)
	}

	for start := 0; start < len(addresses); start += batchSize {
		end := min(start+batchSize, len(addresses))

		results, err := uc.discoverer.Discovery(ctx, addresses[start:end])
		if err != nil {
			uc.registry.Fail(subnetID, err.Error())
			log.Printf("discovery: sweep of subnet %d failed while descovering: %v", subnetID, err)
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
			log.Printf("discovery: sweep of subnet %d failed while saving: %v", subnetID, err)
			return
		}

		uc.registry.Progress(subnetID, len(results), responded)
		log.Printf("discovery progress, subnetID: %d, discovered: %d, responded: %d", subnetID, len(results), responded)
	}

	uc.registry.Complete(subnetID)
	log.Println("discovery completed")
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
