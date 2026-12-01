package ip

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/internal/usecase/audit"
	"github.com/luanmateuz/proipam/pkg/errors"
)

type AllocateIPInput struct {
	SubnetID   int
	IPAddress  string
	MACAddress string
	Status     entity.AllocationStatus
	Hostname   string
	Note       string
}

type AllocateIPOutput struct {
	IP *entity.IP
}

type AllocateIPUseCase struct {
	ipRepo     ports.IPRepository
	subnetRepo ports.SubnetRepository
	calculator *service.IPCalculator
	audit      *audit.Recorder
}

func NewAllocateIPUseCase(ipRepo ports.IPRepository, subnetRepo ports.SubnetRepository, calculator *service.IPCalculator, recorder *audit.Recorder) *AllocateIPUseCase {
	return &AllocateIPUseCase{
		ipRepo:     ipRepo,
		subnetRepo: subnetRepo,
		calculator: calculator,
		audit:      recorder,
	}
}

func (uc *AllocateIPUseCase) Execute(ctx context.Context, input AllocateIPInput) (*AllocateIPOutput, error) {
	var ip *entity.IP

	err := uc.audit.Run(ctx, func(ctx context.Context) (*entity.AuditEvent, error) {
		subnet, err := uc.subnetRepo.FindByID(ctx, input.SubnetID)
		if err != nil {
			return nil, err
		}

		ip, err = entity.NewIP(
			input.SubnetID,
			input.IPAddress,
			input.MACAddress,
			input.Status,
			input.Hostname,
			input.Note,
		)
		if err != nil {
			return nil, err
		}

		// Validate IP allocation is within subnet and not reserved
		if err := uc.calculator.ValidateIPAllocationInSubnet(ip, subnet); err != nil {
			return nil, err
		}

		// Check ip already allocated
		exists, err := uc.ipRepo.ExistsInSubnet(ctx, ip.SubnetID, ip.IPAddress)
		if err != nil {
			return nil, err
		}

		if exists {
			return nil, errors.NewConflictError("ip", "ip address is already allocated in this subnet")
		}

		if err := uc.ipRepo.Create(ctx, ip); err != nil {
			return nil, err
		}

		return audit.Created(entity.AuditIP, ip.ID, ip)
	})
	if err != nil {
		return nil, err
	}

	return &AllocateIPOutput{
		IP: ip,
	}, nil
}
