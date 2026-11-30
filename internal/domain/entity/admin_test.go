package entity

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestNewAdmin(t *testing.T) {
	admin := NewAdmin("hash", true, []byte("key"))

	require.Equal(t, "hash", admin.PasswordHash)
	require.True(t, admin.DefaultPassword)
	require.Equal(t, 1, admin.SessionVersion)
	require.Equal(t, []byte("key"), admin.SigningKey)
	require.False(t, admin.HasAPIToken(), "a new administrator has no API Token")
	require.False(t, admin.CreatedAt.IsZero())
}

func TestValidatePassword(t *testing.T) {
	testCases := []struct {
		name     string
		password string
		valid    bool
	}{
		{"8 characters", "12345678", true},
		{"7 characters", "1234567", false},
		{"72 characters", strings.Repeat("p", 72), true},
		{"73 characters", strings.Repeat("p", 73), false},
		{"empty", "", false},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePassword(tt.password)

			if tt.valid {
				require.NoError(t, err)
				return
			}

			validationErr := &errors.ValidationError{}
			require.ErrorAs(t, err, &validationErr)
			require.Equal(t, "password", validationErr.Field)
		})
	}
}

func TestAdmin_SetPasswordRevokeSessions(t *testing.T) {
	admin := NewAdmin("old", true, []byte("key"))

	require.True(t, admin.IsActiveSession(1))

	admin.SetPassword("new", false)

	require.Equal(t, "new", admin.PasswordHash)
	require.False(t, admin.DefaultPassword)
	require.False(t, admin.IsActiveSession(1), "session issued before the change are revoked")
	require.True(t, admin.IsActiveSession(2))
}

func TestAdmin_APIToken(t *testing.T) {
	admin := NewAdmin("hash", false, []byte("key"))
	require.False(t, admin.IsActiveAPIToken(""), "an empty id never matches")

	admin.EnableAPIToken("first")
	require.True(t, admin.HasAPIToken())
	require.True(t, admin.IsActiveAPIToken("first"))
	require.NotNil(t, admin.APITokenCreatedAt)

	admin.EnableAPIToken("second")
	require.False(t, admin.IsActiveAPIToken("first"), "a new token revokes the previous one")
	require.True(t, admin.IsActiveAPIToken("second"))

	admin.DisableAPIToken()
	require.False(t, admin.HasAPIToken())
	require.False(t, admin.IsActiveAPIToken("second"))
	require.False(t, admin.IsActiveAPIToken(""))
	require.Nil(t, admin.APITokenCreatedAt)
}
