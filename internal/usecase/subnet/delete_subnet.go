package subnet

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/internal/usecase/audit"
	"github.com/luanmateuz/proipam/pkg/errors"
)

type DeleteSubnetInput struct {
	SubnetID int
}

type DeleteSubnetOutput struct {
	Success bool
}

type DeleteSubnetUseCase struct {
	subnetRepo    ports.SubnetRepository
	discoveryRepo ports.DiscoveryRepository
	audit         *audit.Recorder
}

func NewDeleteSubnetUseCase(subnetRepo ports.SubnetRepository, discoveryRepo ports.DiscoveryRepository, recorder *audit.Recorder) *DeleteSubnetUseCase {
	return &DeleteSubnetUseCase{
		subnetRepo:    subnetRepo,
		discoveryRepo: discoveryRepo,
		audit:         recorder,
	}
}

func (uc *DeleteSubnetUseCase) Execute(ctx context.Context, input DeleteSubnetInput) (*DeleteSubnetOutput, error) {
	err := uc.audit.Run(ctx, func(ctx context.Context) (*entity.AuditEvent, error) {
		// Read before the deletion, to record how the subnet was.
		subnet, err := uc.subnetRepo.FindByID(ctx, input.SubnetID)
		if err != nil {
			return nil, err
		}

		ipCount, err := uc.subnetRepo.CountIPs(ctx, subnet.ID)
		if err != nil {
			return nil, err
		}
		if ipCount > 0 {
			return nil, errors.NewCoreRuleError("subnet_has_ips", "cannot delete subnet with allocated ip addresses")
		}

		// delete discovery result
		if err := uc.discoveryRepo.DeleteBySubnetID(ctx, subnet.ID); err != nil {
			return nil, err
		}

		if err := uc.subnetRepo.Delete(ctx, input.SubnetID); err != nil {
			return nil, err
		}

		return audit.Deleted(entity.AuditSubnet, subnet.ID, subnet)
	})
	if err != nil {
		return nil, err
	}

	return &DeleteSubnetOutput{
		Success: true,
	}, nil
}
