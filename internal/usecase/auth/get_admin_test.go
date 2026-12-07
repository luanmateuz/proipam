package auth

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/mocks"
	ipamerrors "github.com/luanmateuz/proipam/pkg/errors"
)

func TestGetAdminUseCase(t *testing.T) {
	t.Run("returns the configured username and public state", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		ctx := t.Context()
		admin := newTestAdmin(t, "proipam")
		admin.EnableAPIToken("token-id")

		repo.EXPECT().Get(ctx).Return(admin, nil).Once()

		output, err := NewGetAdminUseCase(repo, testUsername).Execute(ctx)

		require.NoError(t, err)
		require.Equal(t, &GetAdminOutput{
			Username:          testUsername,
			DefaultPassword:   true,
			APITokenCreatedAt: admin.APITokenCreatedAt,
		}, output)
	})

	t.Run("returns a nil token date without api token", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		ctx := t.Context()

		repo.EXPECT().Get(ctx).Return(newTestAdmin(t, testPassword), nil).Once()

		output, err := NewGetAdminUseCase(repo, testUsername).Execute(ctx)

		require.NoError(t, err)
		require.False(t, output.DefaultPassword)
		require.Nil(t, output.APITokenCreatedAt)
	})

	t.Run("propagates the repository error", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		ctx := t.Context()
		notFound := ipamerrors.NewNotFoundError(adminResourceID, "admin")

		repo.EXPECT().Get(ctx).Return(nil, notFound).Once()

		output, err := NewGetAdminUseCase(repo, testUsername).Execute(ctx)

		require.Nil(t, output)
		requireErrorAs[*ipamerrors.NotFoundError](t, err)
	})
}
