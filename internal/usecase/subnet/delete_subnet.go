package subnet

import (
	"context"

	"github.com/luanmateuz/proipam/internal/ports"
)

type DeleteSubnetInput struct {
	SubnetID int
}

type DeleteSubnetOutput struct {
	Success bool
}

type DeleteSubnetUseCase struct {
	subnetRepo ports.SubnetRepository
}

func NewDeleteSubnetUseCase(subnetRepo ports.SubnetRepository) *DeleteSubnetUseCase {
	return &DeleteSubnetUseCase{
		subnetRepo: subnetRepo,
	}
}

func (uc *DeleteSubnetUseCase) Execute(ctx context.Context, input DeleteSubnetInput) (*DeleteSubnetOutput, error) {
	err := uc.subnetRepo.Delete(ctx, input.SubnetID)
	if err != nil {
		return nil, err
	}

	return &DeleteSubnetOutput{
		Success: true,
	}, nil
}
