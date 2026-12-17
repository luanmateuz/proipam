package gorm

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/luanmateuz/proipam/internal/adapter/repository/gorm/model"
	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	domainErrors "github.com/luanmateuz/proipam/pkg/errors"
)

type auditRepository struct {
	db *gorm.DB
}

func NewAuditRepository(db *gorm.DB) ports.AuditRepository {
	return &auditRepository{db: db}
}

func (r *auditRepository) Insert(ctx context.Context, event *entity.AuditEvent) error {
	gormModel := domainToAuditModel(event)

	if err := conn(ctx, r.db).Create(gormModel).Error; err != nil {
		return domainErrors.NewInternalError("failed to insert audit event", err)
	}

	event.ID = gormModel.ID

	return nil
}

func (r *auditRepository) List(ctx context.Context, filter ports.AuditFilter, limit, offset int) ([]*entity.AuditEvent, int64, error) {
	filtered := func() *gorm.DB {
		query := conn(ctx, r.db).Model(&model.AuditLog{})

		if filter.ResourceType != "" {
			query = query.Where("resource_type = ?", string(filter.ResourceType))
		}

		if filter.ResourceID > 0 {
			query = query.Where("resource_id = ?", filter.ResourceID)
		}

		if filter.Action != "" {
			query = query.Where("action = ?", string(filter.Action))
		}

		return query
	}

	var total int64
	if err := filtered().Count(&total).Error; err != nil {
		return nil, 0, domainErrors.NewInternalError("failed to count audit events", err)
	}

	var rows []model.AuditLog

	err := filtered().Omit("before", "after").Order("occurred_at DESC, id DESC").Limit(limit).Offset(offset).Find(&rows).Error
	if err != nil {
		return nil, 0, domainErrors.NewInternalError("failed to list audit events", err)
	}

	events := make([]*entity.AuditEvent, 0, len(rows))
	for index := range rows {
		events = append(events, auditModelToDomain(&rows[index]))
	}

	return events, total, nil
}

func (r *auditRepository) FindByID(ctx context.Context, id int) (*entity.AuditEvent, error) {
	var gormModel model.AuditLog

	err := conn(ctx, r.db).Where("id = ?", id).First(&gormModel).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainErrors.NewNotFoundError(id, "audit event")
		}

		return nil, domainErrors.NewInternalError("failed to find audit event", err)
	}

	return auditModelToDomain(&gormModel), nil
}

// LatestOccurredAt picks the event with the largest id of each resource. Events are only
// inserted, so it is the most recent one, and occurred_at is read as a datetime column
// instead of the text a MAX(occurred_at) would return.
func (r *auditRepository) LatestOccurredAt(ctx context.Context, action entity.AuditAction, resourceType entity.AuditResourceType) (map[int]time.Time, error) {
	latestIDs := conn(ctx, r.db).Model(&model.AuditLog{}).
		Select("MAX(id)").
		Where("action = ? AND resource_type = ?", string(action), string(resourceType)).
		Group("resource_id")

	var rows []model.AuditLog

	err := conn(ctx, r.db).Select("resource_id", "occurred_at").Where("id IN (?)", latestIDs).Find(&rows).Error
	if err != nil {
		return nil, domainErrors.NewInternalError("failed to find the latest audit events", err)
	}

	latest := make(map[int]time.Time, len(rows))
	for _, row := range rows {
		latest[row.ResourceID] = row.OccurredAt.UTC()
	}

	return latest, nil
}

// OccurredSince compares occurred_at as text, which is correct because every event is
// stored in UTC (domainToAuditModel) and since is passed in UTC too.
func (r *auditRepository) OccurredSince(ctx context.Context, since time.Time) ([]time.Time, error) {
	var occurredAt []time.Time

	err := conn(ctx, r.db).Model(&model.AuditLog{}).
		Where("occurred_at >= ?", since.UTC()).
		Order("occurred_at, id").
		Pluck("occurred_at", &occurredAt).Error
	if err != nil {
		return nil, domainErrors.NewInternalError("failed to list the audit event dates", err)
	}

	for index := range occurredAt {
		occurredAt[index] = occurredAt[index].UTC()
	}

	return occurredAt, nil
}

func domainToAuditModel(event *entity.AuditEvent) *model.AuditLog {
	return &model.AuditLog{
		ID:           event.ID,
		OccurredAt:   event.OccurredAt.UTC(),
		Actor:        event.Actor,
		Credential:   string(event.Credential),
		Action:       string(event.Action),
		ResourceType: string(event.ResourceType),
		ResourceID:   event.ResourceID,
		Before:       snapshotToColumn(event.Before),
		After:        snapshotToColumn(event.After),
	}
}

func auditModelToDomain(gormModel *model.AuditLog) *entity.AuditEvent {
	return &entity.AuditEvent{
		ID:           gormModel.ID,
		OccurredAt:   gormModel.OccurredAt.UTC(),
		Actor:        gormModel.Actor,
		Credential:   entity.AuditCredential(gormModel.Credential),
		Action:       entity.AuditAction(gormModel.Action),
		ResourceType: entity.AuditResourceType(gormModel.ResourceType),
		ResourceID:   gormModel.ResourceID,
		Before:       columnToSnapshot(gormModel.Before),
		After:        columnToSnapshot(gormModel.After),
	}
}

func snapshotToColumn(snapshot json.RawMessage) *string {
	if len(snapshot) == 0 {
		return nil
	}

	value := string(snapshot)

	return &value
}

func columnToSnapshot(column *string) json.RawMessage {
	if column == nil {
		return nil
	}

	return json.RawMessage(*column)
}
