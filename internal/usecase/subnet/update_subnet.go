package subnet

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/internal/usecase/audit"
)

type UpdateSubnetInput struct {
	ID          int
	Name        string
	Description string
	VlanID      *int
}

type UpdateSubnetOutput struct {
	Subnet *entity.Subnet
}

type UpdateSubnetUseCase struct {
	subnetRepo ports.SubnetRepository
	audit      *audit.Recorder
}

func NewUpdateSubnetUseCase(subnetRepo ports.SubnetRepository, recorder *audit.Recorder) *UpdateSubnetUseCase {
	return &UpdateSubnetUseCase{
		subnetRepo: subnetRepo,
		audit:      recorder,
	}
}

func (uc *UpdateSubnetUseCase) Execute(ctx context.Context, input UpdateSubnetInput) (*UpdateSubnetOutput, error) {
	var subnet *entity.Subnet

	err := uc.audit.Run(ctx, func(ctx context.Context) (*entity.AuditEvent, error) {
		var err error

		subnet, err = uc.subnetRepo.FindByID(ctx, input.ID)
		if err != nil {
			return nil, err
		}

		before, err := audit.Snapshot(subnet)
		if err != nil {
			return nil, err
		}

		if err := subnet.Update(input.Name, input.Description, input.VlanID); err != nil {
			return nil, err
		}

		if err := uc.subnetRepo.Update(ctx, subnet); err != nil {
			return nil, err
		}

		return audit.Updated(entity.AuditSubnet, subnet.ID, before, subnet)
	})
	if err != nil {
		return nil, err
	}

	return &UpdateSubnetOutput{
		Subnet: subnet,
	}, nil
}
