package entity

import (
	"encoding/json"
	"time"
)

type AuditAction string

const (
	AuditCreate          AuditAction = "create"
	AuditUpdate          AuditAction = "update"
	AuditDelete          AuditAction = "delete"
	AuditDiscoveryStart  AuditAction = "discovery_start"
	AuditDiscoveryFinish AuditAction = "discovery_finish"
)

func (a AuditAction) IsValid() bool {
	switch a {
	case AuditCreate, AuditUpdate, AuditDelete, AuditDiscoveryStart, AuditDiscoveryFinish:
		return true
	default:
		return false
	}
}

type AuditResourceType string

const (
	AuditOrganization AuditResourceType = "organization"
	AuditNetwork      AuditResourceType = "network"
	AuditSubnet       AuditResourceType = "subnet"
	AuditIP           AuditResourceType = "ip"
	AuditAdmin        AuditResourceType = "admin"
)

func (a AuditResourceType) IsValid() bool {
	switch a {
	case AuditOrganization, AuditNetwork, AuditSubnet, AuditIP, AuditAdmin:
		return true
	default:
		return false
	}
}

type AuditCredential string

const (
	AuditCredentialSession AuditCredential = "session"
	AuditCredentialAPI     AuditCredential = "api"
	AuditCredentialNone    AuditCredential = "none"
)

const (
	AuditActorAnonymous string = "anonymous"
	AuditActorCLI       string = "cli"
)

type AuditEvent struct {
	ID           int
	OccurredAt   time.Time
	Actor        string
	Credential   AuditCredential
	Action       AuditAction
	ResourceType AuditResourceType
	ResourceID   int
	Before       json.RawMessage
	After        json.RawMessage
}
