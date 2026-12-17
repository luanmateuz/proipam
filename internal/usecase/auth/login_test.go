package auth

import (
	stdErrors "errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/mocks"
	ipamerrors "github.com/luanmateuz/proipam/pkg/errors"
)

func TestLoginUseCase(t *testing.T) {
	t.Run("issues a session with the admin session version and configured ttl", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		tokens := mocks.NewTokenServiceMock(t)
		ctx := t.Context()
		admin := newTestAdmin(t, testPassword)
		admin.SessionVersion = 3
		expiresAt := time.Now().Add(testTTL)

		repo.EXPECT().Get(ctx).Return(admin, nil).Once()
		tokens.EXPECT().IssueSession(testUsername, 3, testTTL).Return("session-token", expiresAt, nil).Once()

		output, err := NewLoginUseCase(repo, tokens, testUsername, testTTL).
			Execute(ctx, LoginInput{Username: testUsername, Password: testPassword})

		require.NoError(t, err)
		require.Equal(t, &SessionOutput{Token: "session-token", ExpiresAt: expiresAt}, output)
	})

	rejected := []struct {
		name  string
		input LoginInput
	}{
		{name: "wrong username", input: LoginInput{Username: "root", Password: testPassword}},
		{name: "wrong password", input: LoginInput{Username: testUsername, Password: "wrong-password"}},
		{name: "wrong username and password", input: LoginInput{Username: "root", Password: "wrong-password"}},
		{name: "empty credentials", input: LoginInput{}},
		{name: "username with different case", input: LoginInput{Username: "Admin", Password: testPassword}},
	}

	for _, tc := range rejected {
		t.Run("rejects "+tc.name, func(t *testing.T) {
			repo := mocks.NewAdminRepositoryMock(t)
			tokens := mocks.NewTokenServiceMock(t)
			ctx := t.Context()

			repo.EXPECT().Get(ctx).Return(newTestAdmin(t, testPassword), nil).Once()

			output, err := NewLoginUseCase(repo, tokens, testUsername, testTTL).Execute(ctx, tc.input)

			require.Nil(t, output)
			requireErrorAs[*ipamerrors.UnauthorizedError](t, err)
		})
	}

	t.Run("propagates the repository error", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		tokens := mocks.NewTokenServiceMock(t)
		ctx := t.Context()
		dbErr := ipamerrors.NewInternalError("database down", nil)

		repo.EXPECT().Get(ctx).Return(nil, dbErr).Once()

		output, err := NewLoginUseCase(repo, tokens, testUsername, testTTL).
			Execute(ctx, LoginInput{Username: testUsername, Password: testPassword})

		require.Nil(t, output)
		require.ErrorIs(t, err, dbErr)
	})

	t.Run("wraps the token issue error as internal", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		tokens := mocks.NewTokenServiceMock(t)
		ctx := t.Context()
		signErr := stdErrors.New("sign failed")

		repo.EXPECT().Get(ctx).Return(newTestAdmin(t, testPassword), nil).Once()
		tokens.EXPECT().IssueSession(testUsername, 1, testTTL).Return("", time.Time{}, signErr).Once()

		output, err := NewLoginUseCase(repo, tokens, testUsername, testTTL).
			Execute(ctx, LoginInput{Username: testUsername, Password: testPassword})

		require.Nil(t, output)
		requireErrorAs[*ipamerrors.InternalError](t, err)
		require.ErrorIs(t, err, signErr)
	})
}
