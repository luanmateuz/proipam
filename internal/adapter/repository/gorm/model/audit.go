package model

import "time"

type AuditLog struct {
	ID           int       `gorm:"type:integer;primaryKey"`
	OccurredAt   time.Time `gorm:"not null;index:idx_audit_occurred_at"`
	Actor        string    `gorm:"type:text;not null"`
	Credential   string    `gorm:"type:text;not null;check:chk_audit_credential,credential IN ('session', 'api', 'none')"`
	Action       string    `gorm:"type:text;not null;check:chk_audit_action,action IN ('create','update','delete','discovery_start','discovery_finish')"`
	ResourceType string    `gorm:"type:text;not null;index:idx_audit_resource,priority:1"`
	ResourceID   int       `gorm:"type:integer;not null;index:idx_audit_resource,priority:2"`
	Before       *string   `gorm:"type:text"`
	After        *string   `gorm:"type:text"`
}

func (AuditLog) TableName() string {
	return "audit_log"
}
