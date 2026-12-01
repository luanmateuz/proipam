package entity

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAuditAction_IsValid(t *testing.T) {
	for _, action := range []AuditAction{AuditCreate, AuditUpdate, AuditDelete, AuditDiscoveryStart, AuditDiscoveryFinish} {
		require.True(t, action.IsValid(), action)
	}

	for _, action := range []AuditAction{"", "read", "login", "CREATE"} {
		require.False(t, action.IsValid(), action)
	}
}

func TestAuditResourceType_IsValid(t *testing.T) {
	for _, resource := range []AuditResourceType{AuditOrganization, AuditNetwork, AuditSubnet, AuditIP, AuditAdmin} {
		require.True(t, resource.IsValid(), resource)
	}

	for _, resource := range []AuditResourceType{"", "discovery", "token", "IP"} {
		require.False(t, resource.IsValid(), resource)
	}
}

// snapshotKeys returns the JSON field names of value, as they appear in an audit snapshot.
func snapshotKeys(t *testing.T, value any) []string {
	t.Helper()

	data, err := json.Marshal(value)
	require.NoError(t, err)

	fields := map[string]json.RawMessage{}
	require.NoError(t, json.Unmarshal(data, &fields))

	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	return keys
}

// The snapshots use the field names of the API. Renaming a json tag changes what the
// audit log records, so the names are pinned here.
func TestSnapshotFieldNames(t *testing.T) {
	vlanID := 10
	now := time.Now()

	tests := []struct {
		name     string
		value    any
		expected []string
	}{
		{
			"organization",
			Organization{ID: 1, Name: "Org", Code: "ORG", CreatedAt: now, UpdatedAt: now},
			[]string{"active", "code", "contact", "createdAt", "description", "id", "name", "updatedAt"},
		},
		{
			"network",
			Network{ID: 1, OrganizationID: 1, Network: "10.0.0.0", CIDR: 8, Tags: []string{"core"}, CreatedAt: now, UpdatedAt: now},
			[]string{"cidr", "createdAt", "description", "id", "network", "organizationId", "tags", "updatedAt"},
		},
		{
			"subnet",
			Subnet{ID: 1, NetworkID: 1, Name: "LAN", Network: "10.0.1.0", CIDR: 24, VlanID: &vlanID, CreatedAt: now, UpdatedAt: now},
			[]string{"cidr", "createdAt", "description", "id", "name", "network", "networkId", "updatedAt", "vlanId"},
		},
		{
			"ip",
			IP{ID: 1, SubnetID: 1, IPAddress: "10.0.1.10", Status: StatusAssigned, Hostname: "srv", CreatedAt: now, UpdatedAt: now},
			[]string{"createdAt", "hostname", "id", "ipAddress", "macAddress", "note", "status", "subnetId", "updatedAt"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, snapshotKeys(t, tt.value))
		})
	}
}

func TestSnapshotValues(t *testing.T) {
	createdAt := time.Date(2026, 11, 25, 10, 30, 0, 0, time.UTC)

	data, err := json.Marshal(Subnet{ID: 7, NetworkID: 2, Name: "LAN", Network: "10.0.1.0", CIDR: 24, CreatedAt: createdAt, UpdatedAt: createdAt})
	require.NoError(t, err)

	require.JSONEq(t, `{
		"id": 7,
		"networkId": 2,
		"name": "LAN",
		"network": "10.0.1.0",
		"cidr": 24,
		"vlanId": null,
		"description": "",
		"createdAt": "2026-11-25T10:30:00Z",
		"updatedAt": "2026-11-25T10:30:00Z"
	}`, string(data), "an absent VLAN is null and times are RFC 3339")
}
