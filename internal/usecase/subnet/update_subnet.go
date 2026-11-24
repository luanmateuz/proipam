package subnet

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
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
}

func NewUpdateSubnetUseCase(subnetRepo ports.SubnetRepository) *UpdateSubnetUseCase {
	return &UpdateSubnetUseCase{
		subnetRepo: subnetRepo,
	}
}

func (uc *UpdateSubnetUseCase) Execute(ctx context.Context, input UpdateSubnetInput) (*UpdateSubnetOutput, error) {
	subnet, err := uc.subnetRepo.FindByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	if err := subnet.Update(input.Name, input.Description, input.VlanID); err != nil {
		return nil, err
	}

	if err := uc.subnetRepo.Update(ctx, subnet); err != nil {
		return nil, err
	}

	return &UpdateSubnetOutput{
		Subnet: subnet,
	}, nil
}
