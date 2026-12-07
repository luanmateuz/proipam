package network

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/usecase/audit/audittest"
)

func newExistingNetwork() *entity.Network {
	return &entity.Network{
		ID:             1,
		OrganizationID: 1,
		Network:        "172.10.0.0",
		CIDR:           16,
		Description:    "Old Description",
		Tags:           []string{"old-tag"},
		CreatedAt:      time.Now().Add(-48 * time.Hour),
		UpdatedAt:      time.Now().Add(-24 * time.Hour),
	}
}

func requireSingleAuditEvent(t *testing.T, rec *audittest.Recorder, action entity.AuditAction, resourceID int) *entity.AuditEvent {
	t.Helper()

	events := rec.Repo.Events()
	require.Len(t, events, 1)

	event := events[0]
	require.Equal(t, action, event.Action)
	require.Equal(t, entity.AuditNetwork, event.ResourceType)
	require.Equal(t, resourceID, event.ResourceID)

	return event
}

// requireNoAuditEvent asserts that nothing was recorded.
func requireNoAuditEvent(t *testing.T, rec *audittest.Recorder) {
	t.Helper()

	require.Empty(t, rec.Repo.Events())
}

// decodeNetworkSnapshot decodes an audit snapshot into a network block.
func decodeNetworkSnapshot(t *testing.T, raw json.RawMessage) *entity.Network {
	t.Helper()

	require.NotEmpty(t, raw)

	network := &entity.Network{}
	require.NoError(t, json.Unmarshal(raw, network))

	return network
}
