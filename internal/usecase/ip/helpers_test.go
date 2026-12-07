package ip

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/usecase/audit/audittest"
)

func newTestNetwork(id int) *entity.Network {
	return &entity.Network{
		ID:             id,
		OrganizationID: 1,
		Network:        "192.168.0.0",
		CIDR:           16,
		Description:    "Network Block used by the IP use case tests",
		Tags:           []string{"test"},
		CreatedAt:      time.Now().Add(-96 * time.Hour),
		UpdatedAt:      time.Now().Add(-72 * time.Hour),
	}
}

func newTestSubnet(id int, network string, cidr int) *entity.Subnet {
	return &entity.Subnet{
		ID:          id,
		NetworkID:   1,
		Network:     network,
		CIDR:        cidr,
		Description: "Subnet used by the IP use case tests",
		CreatedAt:   time.Now().Add(-72 * time.Hour),
		UpdatedAt:   time.Now().Add(-48 * time.Hour),
	}
}

func newTestIP(id, subnetID int, ipAddress, hostname string) *entity.IP {
	return &entity.IP{
		ID:         id,
		SubnetID:   subnetID,
		IPAddress:  ipAddress,
		MACAddress: "aa:bb:cc:dd:ee:ff",
		Status:     entity.StatusAssigned,
		Hostname:   hostname,
		Note:       "IP allocated used by the IP use case tests	",
		CreatedAt:  time.Now().Add(-24 * time.Hour),
		UpdatedAt:  time.Now().Add(-12 * time.Hour),
	}
}

// requireSingleAuditEvent asserts that exactly one audit event was recorded and returns it.
func requireSingleAuditEvent(
	t *testing.T,
	rec *audittest.Recorder,
	action entity.AuditAction,
	resourceType entity.AuditResourceType,
	resourceID int,
) *entity.AuditEvent {
	t.Helper()

	events := rec.Repo.Events()
	require.Len(t, events, 1)

	event := events[0]
	require.Equal(t, action, event.Action)
	require.Equal(t, resourceType, event.ResourceType)
	require.Equal(t, resourceID, event.ResourceID)

	return event
}

func requireNoAuditEvent(t *testing.T, rec *audittest.Recorder) {
	t.Helper()

	require.Empty(t, rec.Repo.Events())
}

func decodeIPSnapshot(t *testing.T, raw json.RawMessage) entity.IP {
	t.Helper()

	require.NotEmpty(t, raw)

	var ip entity.IP
	require.NoError(t, json.Unmarshal(raw, &ip))

	return ip
}
