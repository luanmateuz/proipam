package ip

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/internal/usecase/audit"
)

type ReleaseIPInput struct {
	ID int
}

type ReleaseIPOutput struct {
	Success bool
}

type ReleaseIPUseCase struct {
	ipRepo ports.IPRepository
	audit  *audit.Recorder
}

func NewReleaseIPUseCase(ipRepo ports.IPRepository, recorder *audit.Recorder) *ReleaseIPUseCase {
	return &ReleaseIPUseCase{
		ipRepo: ipRepo,
		audit:  recorder,
	}
}

func (uc *ReleaseIPUseCase) Execute(ctx context.Context, input ReleaseIPInput) (*ReleaseIPOutput, error) {
	err := uc.audit.Run(ctx, func(ctx context.Context) (*entity.AuditEvent, error) {
		// Read before the deletion, to record how the allocation was.
		ip, err := uc.ipRepo.FindByID(ctx, input.ID)
		if err != nil {
			return nil, err
		}

		if err := uc.ipRepo.Delete(ctx, input.ID); err != nil {
			return nil, err
		}

		return audit.Deleted(entity.AuditIP, ip.ID, ip)
	})
	if err != nil {
		return nil, err
	}

	return &ReleaseIPOutput{
		Success: true,
	}, nil
}
