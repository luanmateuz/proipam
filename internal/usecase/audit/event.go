package audit

import (
	"encoding/json"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func Snapshot(resource any) (json.RawMessage, error) {
	if resource == nil {
		return nil, nil
	}

	if raw, ok := resource.(json.RawMessage); ok {
		return raw, nil
	}

	data, err := json.Marshal(resource)
	if err != nil {
		return nil, errors.NewInternalError("failed to serialize the audit snapshot", err)
	}

	return data, nil
}

func New(action entity.AuditAction, resourceType entity.AuditResourceType, resourceID int, before, after any) (*entity.AuditEvent, error) {
	beforeSnapshot, err := Snapshot(before)
	if err != nil {
		return nil, err
	}

	afterSnapshot, err := Snapshot(after)
	if err != nil {
		return nil, err
	}

	return &entity.AuditEvent{
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Before:       beforeSnapshot,
		After:        afterSnapshot,
	}, nil
}

func Created(resourceType entity.AuditResourceType, resourceID int, after any) (*entity.AuditEvent, error) {
	return New(entity.AuditCreate, resourceType, resourceID, nil, after)
}

func Updated(resourceType entity.AuditResourceType, resourceID int, before json.RawMessage, after any) (*entity.AuditEvent, error) {
	return New(entity.AuditUpdate, resourceType, resourceID, before, after)
}

func Deleted(resourceType entity.AuditResourceType, resourceID int, before any) (*entity.AuditEvent, error) {
	return New(entity.AuditDelete, resourceType, resourceID, before, nil)
}

type logSnapshot json.RawMessage

func (s logSnapshot) MarshalJSON() ([]byte, error) {
	if len(s) == 0 {
		return []byte("null"), nil
	}

	return s, nil
}

func (s logSnapshot) MarshalText() ([]byte, error) {
	if len(s) == 0 {
		return []byte("null"), nil
	}

	return s, nil
}
