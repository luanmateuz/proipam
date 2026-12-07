package organization

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/usecase/audit/audittest"
)

func newExistingOrganization() *entity.Organization {
	return &entity.Organization{
		ID:          1,
		Name:        "Test Organization",
		Code:        "TEST-ORG",
		Description: "Test organization description",
		Contact:     "test@organization.com",
		Active:      true,
		CreatedAt:   time.Now().Add(-12 * time.Hour),
		UpdatedAt:   time.Now().Add(-1 * time.Hour),
	}
}

func requireSingleAuditEvent(t *testing.T, rec *audittest.Recorder, action entity.AuditAction, resourceID int) *entity.AuditEvent {
	t.Helper()

	events := rec.Repo.Events()
	require.Len(t, events, 1)

	event := events[0]
	require.Equal(t, action, event.Action)
	require.Equal(t, entity.AuditOrganization, event.ResourceType)
	require.Equal(t, resourceID, event.ResourceID)

	return event
}

// requireNoAuditEvent asserts that nothing was recorded.
func requireNoAuditEvent(t *testing.T, rec *audittest.Recorder) {
	t.Helper()

	require.Empty(t, rec.Repo.Events())
}

// decodeOrganizationSnapshot decodes an audit snapshot into an organization.
func decodeOrganizationSnapshot(t *testing.T, raw json.RawMessage) *entity.Organization {
	t.Helper()

	require.NotEmpty(t, raw)

	org := &entity.Organization{}
	require.NoError(t, json.Unmarshal(raw, org))

	return org
}
