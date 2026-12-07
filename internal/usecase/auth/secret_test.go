package auth

import (
	"encoding/hex"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestHashPassword(t *testing.T) {
	t.Run("produces a bcrypt hash that matches only the original password", func(t *testing.T) {
		hash, err := hashPassword(testPassword)
		require.NoError(t, err)

		cost, err := bcrypt.Cost([]byte(hash))
		require.NoError(t, err)
		require.Equal(t, bcryptCost, cost)

		require.True(t, passwordMatches(hash, testPassword))
		require.False(t, passwordMatches(hash, "other-password"))
		require.False(t, passwordMatches(hash, ""))
	})

	t.Run("salts every hash", func(t *testing.T) {
		first, err := hashPassword(testPassword)
		require.NoError(t, err)

		second, err := hashPassword(testPassword)
		require.NoError(t, err)

		require.NotEqual(t, first, second)
	})

	t.Run("rejects passwords longer than 72 bytes", func(t *testing.T) {
		hash, err := hashPassword(strings.Repeat("x", 73))

		require.ErrorIs(t, err, bcrypt.ErrPasswordTooLong)
		require.Empty(t, hash)
	})

	t.Run("does not match an invalid hash", func(t *testing.T) {
		require.False(t, passwordMatches("not-a-hash", testPassword))
	})
}

func TestRandomID(t *testing.T) {
	first, err := randomID(apiTokenIDBytes)
	require.NoError(t, err)

	second, err := randomID(apiTokenIDBytes)
	require.NoError(t, err)

	decoded, err := hex.DecodeString(first)
	require.NoError(t, err)
	require.Len(t, decoded, apiTokenIDBytes)
	require.NotEqual(t, first, second)
}

func TestRandomBytes(t *testing.T) {
	key, err := randomBytes(signingKeyBytes)

	require.NoError(t, err)
	require.Len(t, key, signingKeyBytes)
}
