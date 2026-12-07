package ports

import (
	"context"
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
)

type AuditFilter struct {
	ResourceType entity.AuditResourceType
	ResourceID   int
	Action       entity.AuditAction
}

type AuditRepository interface {
	// Insert saves a new audit event and set its ID
	// Inside WithinTx it uses the transaction, so its is undone with the change it records
	Insert(ctx context.Context, event *entity.AuditEvent) error

	// List retrieves the events matching filter, the most recent first, and the total count
	// Before and After are not loaded, FindByID returns them
	List(ctx context.Context, filter AuditFilter, limit, offset int) ([]*entity.AuditEvent, int64, error)

	// FindByID retrieves an audit event with its Before and After snapshots
	// Returns NotFoundError if the event does not exists
	FindByID(ctx context.Context, id int) (*entity.AuditEvent, error)

	// LatestOccurredAt returns, for each resource id, when its most recent event with the
	// given action and resource type happened. Resources without such event are absent
	LatestOccurredAt(ctx context.Context, action entity.AuditAction, resourceType entity.AuditResourceType) (map[int]time.Time, error)

	// OccurredSince returns when each event at or after since happened, the oldest first
	OccurredSince(ctx context.Context, since time.Time) ([]time.Time, error)
}
