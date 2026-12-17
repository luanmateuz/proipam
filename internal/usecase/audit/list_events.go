package audit

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/pkg/errors"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

type ListEventsInput struct {
	ResourceType entity.AuditResourceType
	ResourceID   int
	Action       entity.AuditAction
	Page         int
	Limit        int
}

type ListEventsOutput struct {
	Events []*entity.AuditEvent
	Total  int
	Page   int
	Limit  int
}

// ListEventsUseCase lists the audit events, with filters and pagination.
type ListEventsUseCase struct {
	repo ports.AuditRepository
}

func NewListEventsUseCase(repo ports.AuditRepository) *ListEventsUseCase {
	return &ListEventsUseCase{repo: repo}
}

func (uc *ListEventsUseCase) Execute(ctx context.Context, input ListEventsInput) (*ListEventsOutput, error) {
	if input.ResourceType != "" && !input.ResourceType.IsValid() {
		return nil, errors.NewValidationError("resourceType", "resourceType must be organization, network, subnet, ip or admin")
	}

	if input.Action != "" && !input.Action.IsValid() {
		return nil, errors.NewValidationError("action", "action must be create, update, delete, discovery_start or discovery_finish")
	}

	if input.ResourceID < 0 {
		return nil, errors.NewValidationError("resourceId", "resourceId must be a positive integer")
	}

	if input.Page < 1 {
		input.Page = 1
	}

	if input.Limit < 1 {
		input.Limit = defaultListLimit
	}

	input.Limit = min(input.Limit, maxListLimit)

	filter := ports.AuditFilter{
		ResourceType: input.ResourceType,
		ResourceID:   input.ResourceID,
		Action:       input.Action,
	}

	events, total, err := uc.repo.List(ctx, filter, input.Limit, (input.Page-1)*input.Limit)
	if err != nil {
		return nil, err
	}

	return &ListEventsOutput{
		Events: events,
		Total:  int(total),
		Page:   input.Page,
		Limit:  input.Limit,
	}, nil
}
