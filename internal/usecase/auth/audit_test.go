package auth

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/usecase/audit"
)

func TestSnapshotAdmin(t *testing.T) {
	t.Run("exposes only public fields", func(t *testing.T) {
		admin := newTestAdmin(t, testPassword)
		admin.DefaultPassword = true
		admin.EnableAPIToken("secret-token-id")

		require.Equal(t, adminSnapshot{
			DefaultPassword:   true,
			APITokenEnabled:   true,
			APITokenCreatedAt: admin.APITokenCreatedAt,
		}, snapshotAdmin(admin))

		raw, err := audit.Snapshot(snapshotAdmin(admin))
		require.NoError(t, err)

		requireSafeSnapshot(t, raw, admin.PasswordHash, "secret-token-id")
	})

	t.Run("reports a disabled api token", func(t *testing.T) {
		require.Equal(t, adminSnapshot{}, snapshotAdmin(newTestAdmin(t, testPassword)))
	})
}
