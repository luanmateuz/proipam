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
	Enabled      bool
	MaxAddresses int
	BatchSize    int
	ProbeTimeout time.Duration
}

type StartSubnetDiscoveryUseCase struct {
	subnetRepo    ports.SubnetRepository
	discoveryRepo ports.DiscoveryRepository
	prober        ports.Prober
	calculator    *service.IPCalculator
	registry      *Registry
	options       Options
}

func NewStartSubnetDiscoveryUseCase(
	subnetRepo ports.SubnetRepository,
	discoveryRepo ports.DiscoveryRepository,
	prober ports.Prober,
	calculator *service.IPCalculator,
	registry *Registry,
	options Options,
) *StartSubnetDiscoveryUseCase {
	return &StartSubnetDiscoveryUseCase{
		subnetRepo:    subnetRepo,
		discoveryRepo: discoveryRepo,
		prober:        prober,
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

	addresses := uc.probeableAddresses(subnet)

	if len(addresses) == 0 {
		return nil, errors.NewCoreRuleError("nothing_to_probe", "subnet has no usable address to probe")
	}

	if len(addresses) > uc.options.MaxAddresses {
		return nil, errors.NewCoreRuleError("subnet_too_long", "subnet has more addresses than discovery.max_addresses allows")
	}

	scan, accepted := uc.registry.Begin(subnet.ID, len(addresses))
	if !accepted {
		return nil, errors.NewConflictError("discovery", "a discovery sweep is already running for this subnet")
	}

	go uc.sweep(subnet.ID, addresses)

	return &StartSubnetDiscoveryOutput{
		Subnet: subnet,
		Scan:   scan,
	}, nil
}

func (uc *StartSubnetDiscoveryUseCase) probeableAddresses(subnet *entity.Subnet) []string {
	total := subnet.GetTotalIPs()

	enumerated := uc.calculator.EnumerateSubnetIPAddresses(subnet, 0, total)
	addresses := make([]string, 0, len(enumerated))

	for _, address := range enumerated {
		addresses = append(addresses, address.IPAddress)
	}

	return addresses
}

func (uc *StartSubnetDiscoveryUseCase) sweep(subnetID int, addresses []string) {
	ctx, cancel := context.WithTimeout(context.Background(), uc.sweepDeadline(len(addresses)))
	defer cancel()
	log.Println("discovery trigged")

	batchSize := uc.options.BatchSize
	if batchSize < 1 {
		batchSize = len(addresses)
	}

	for start := 0; start < len(addresses); start += batchSize {
		end := min(start+batchSize, len(addresses))

		results, err := uc.prober.Probe(ctx, addresses[start:end])
		if err != nil {
			uc.registry.Fail(subnetID, err.Error())
			log.Printf("discovery: sweep of subnet %d failed while probing: %v", subnetID, err)
			return
		}

		probeAt := time.Now()
		probes := make([]*entity.AddressProbe, 0, len(results))
		responded := 0

		for _, result := range results {
			if result.Responded {
				responded++
			}

			probes = append(probes, &entity.AddressProbe{
				SubnetID:  subnetID,
				IPAddress: result.IPAddress,
				Responded: result.Responded,
				RTT:       result.RTT,
				ProbedAt:  probeAt,
			})
		}

		if err := uc.discoveryRepo.SaveProbes(ctx, probes); err != nil {
			uc.registry.Fail(subnetID, err.Error())
			log.Printf("discovery: sweep of subnet %d failed while saving: %v", subnetID, err)
			return
		}

		uc.registry.Progress(subnetID, len(results), responded)
		log.Printf("discovery progress, subnetID: %d, probed: %d, responded: %d", subnetID, len(results), responded)
	}

	uc.registry.Complete(subnetID)
	log.Println("discovery completed")
}

func (uc *StartSubnetDiscoveryUseCase) sweepDeadline(addressCount int) time.Duration {
	batchSize := uc.options.BatchSize
	if batchSize < 1 {
		batchSize = addressCount
	}

	probeTimeout := uc.options.ProbeTimeout
	if probeTimeout <= 0 {
		probeTimeout = 2 * time.Second
	}

	batches := (addressCount + batchSize - 1) / batchSize

	return time.Duration(batches)*probeTimeout*2 + 30*time.Second
}
