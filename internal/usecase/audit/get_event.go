package audit

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
)

// GetEventUseCase returns an audit event with its Before and After snapshots.
type GetEventUseCase struct {
	repo ports.AuditRepository
}

func NewGetEventUseCase(repo ports.AuditRepository) *GetEventUseCase {
	return &GetEventUseCase{repo: repo}
}

func (uc *GetEventUseCase) Execute(ctx context.Context, id int) (*entity.AuditEvent, error) {
	return uc.repo.FindByID(ctx, id)
}
