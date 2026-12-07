package subnet

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/usecase/audit/audittest"
)

func newTestSubnet(id int, network string, cidr int) *entity.Subnet {
	return &entity.Subnet{
		ID:          id,
		NetworkID:   1,
		Name:        "Test Subnet",
		Network:     network,
		CIDR:        cidr,
		Description: "Subnet used by the subnet use case tests",
		CreatedAt:   time.Now().Add(-72 * time.Hour),
		UpdatedAt:   time.Now().Add(-48 * time.Hour),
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

func decodeSubnetSnapshot(t *testing.T, raw json.RawMessage) entity.Subnet {
	t.Helper()

	require.NotEmpty(t, raw)

	var subnet entity.Subnet
	require.NoError(t, json.Unmarshal(raw, &subnet))

	return subnet
}
