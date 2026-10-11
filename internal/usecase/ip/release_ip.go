package ip

import (
	"context"

	"github.com/luanmateuz/proipam/internal/ports"
)

type ReleaseIPInput struct {
	ID int
}

type ReleaseIPOutput struct {
	Success bool
}

type ReleaseIPUseCase struct {
	ipRepo ports.IPRepository
}

func NewReleaseIPUseCase(ipRepo ports.IPRepository) *ReleaseIPUseCase {
	return &ReleaseIPUseCase{
		ipRepo: ipRepo,
	}
}

func (uc *ReleaseIPUseCase) Execute(ctx context.Context, input ReleaseIPInput) (*ReleaseIPOutput, error) {
	err := uc.ipRepo.Delete(ctx, input.ID)
	if err != nil {
		return nil, err
	}

	return &ReleaseIPOutput{
		Success: true,
	}, nil
}
