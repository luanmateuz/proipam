package auth

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/usecase/audit/audittest"
	ipamerrors "github.com/luanmateuz/proipam/pkg/errors"
)

func TestBootstrapUseCase(t *testing.T) {
	t.Run("creates the admin when none exists", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		ctx := t.Context()

		var created *entity.Admin

		repo.EXPECT().Get(ctx).Return(nil, ipamerrors.NewNotFoundError(adminResourceID, "admin")).Once()
		repo.EXPECT().Create(ctx, mock.Anything).
			Run(func(_ context.Context, admin *entity.Admin) { created = admin }).
			Return(nil).Once()

		admin, err := NewBoostrapUseCase(repo, discardLogger()).Execute(ctx, testPassword)

		require.NoError(t, err)
		require.Same(t, created, admin)
		require.True(t, passwordMatches(admin.PasswordHash, testPassword))
		require.NotEqual(t, testPassword, admin.PasswordHash)
		require.False(t, admin.DefaultPassword)
		require.Equal(t, 1, admin.SessionVersion)
		require.Len(t, admin.SigningKey, signingKeyBytes)
		require.False(t, admin.HasAPIToken())
	})

	t.Run("flags the default password on creation", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		ctx := t.Context()

		repo.EXPECT().Get(ctx).Return(nil, ipamerrors.NewNotFoundError(adminResourceID, "admin")).Once()
		repo.EXPECT().Create(ctx, mock.Anything).Return(nil).Once()

		admin, err := NewBoostrapUseCase(repo, discardLogger()).Execute(ctx, entity.DefaultPassword)

		require.NoError(t, err)
		require.True(t, admin.DefaultPassword)
		require.True(t, passwordMatches(admin.PasswordHash, entity.DefaultPassword))
	})

	t.Run("creates a different signing key every time", func(t *testing.T) {
		keys := make([][]byte, 0, 2)

		for range 2 {
			repo := mocks.NewAdminRepositoryMock(t)
			ctx := t.Context()

			repo.EXPECT().Get(ctx).Return(nil, ipamerrors.NewNotFoundError(adminResourceID, "admin")).Once()
			repo.EXPECT().Create(ctx, mock.Anything).Return(nil).Once()

			admin, err := NewBoostrapUseCase(repo, discardLogger()).Execute(ctx, testPassword)
			require.NoError(t, err)

			keys = append(keys, admin.SigningKey)
		}

		require.NotEqual(t, keys[0], keys[1])
	})

	t.Run("reuses the existing admin", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		ctx := t.Context()
		existing := newTestAdmin(t, testPassword)
		hash := existing.PasswordHash

		repo.EXPECT().Get(ctx).Return(existing, nil).Once()

		admin, err := NewBoostrapUseCase(repo, discardLogger()).Execute(ctx, testPassword)

		require.NoError(t, err)
		require.Same(t, existing, admin)
		require.Equal(t, hash, admin.PasswordHash)
		require.Equal(t, 1, admin.SessionVersion)
	})

	t.Run("ignores a config password that differs from the stored one", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		ctx := t.Context()
		existing := newTestAdmin(t, testPassword)
		hash := existing.PasswordHash

		repo.EXPECT().Get(ctx).Return(existing, nil).Once()

		admin, err := NewBoostrapUseCase(repo, discardLogger()).Execute(ctx, "another-config-password")

		require.NoError(t, err)
		require.Same(t, existing, admin)
		require.Equal(t, hash, admin.PasswordHash)
		require.True(t, passwordMatches(admin.PasswordHash, testPassword))
	})

	t.Run("propagates repository errors other than not found", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		ctx := t.Context()
		dbErr := ipamerrors.NewInternalError("database down", nil)

		repo.EXPECT().Get(ctx).Return(nil, dbErr).Once()

		admin, err := NewBoostrapUseCase(repo, discardLogger()).Execute(ctx, testPassword)

		require.Nil(t, admin)
		require.ErrorIs(t, err, dbErr)
		requireErrorAs[*ipamerrors.InternalError](t, err)
	})

	t.Run("propagates the create error", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		ctx := t.Context()
		dbErr := ipamerrors.NewInternalError("insert failed", nil)

		repo.EXPECT().Get(ctx).Return(nil, ipamerrors.NewNotFoundError(adminResourceID, "admin")).Once()
		repo.EXPECT().Create(ctx, mock.Anything).Return(dbErr).Once()

		admin, err := NewBoostrapUseCase(repo, discardLogger()).Execute(ctx, testPassword)

		require.Nil(t, admin)
		require.ErrorIs(t, err, dbErr)
	})

	t.Run("fails without creating when the password cannot be hashed", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		ctx := t.Context()

		repo.EXPECT().Get(ctx).Return(nil, ipamerrors.NewNotFoundError(adminResourceID, "admin")).Once()

		admin, err := NewBoostrapUseCase(repo, discardLogger()).Execute(ctx, strings.Repeat("x", 73))

		require.Nil(t, admin)
		require.Error(t, err)
	})
}

func TestResetPasswordUseCase(t *testing.T) {
	t.Run("creates the admin when none exists and records a create event", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		rec := audittest.New()

		var created *entity.Admin

		repo.EXPECT().Get(cliContext()).Return(nil, ipamerrors.NewNotFoundError(adminResourceID, "admin")).Once()
		repo.EXPECT().Create(cliContext(), mock.Anything).
			Run(func(_ context.Context, admin *entity.Admin) { created = admin }).
			Return(nil).Once()

		err := NewResetPasswordUseCase(repo, discardLogger(), rec.Recorder).Execute(t.Context(), testPassword)

		require.NoError(t, err)
		require.NotNil(t, created)
		require.True(t, passwordMatches(created.PasswordHash, testPassword))
		require.False(t, created.DefaultPassword)
		require.Equal(t, 1, rec.Tx.Calls())

		events := rec.Repo.Events()
		require.Len(t, events, 1)

		event := events[0]
		require.Equal(t, entity.AuditCreate, event.Action)
		require.Equal(t, entity.AuditAdmin, event.ResourceType)
		require.Equal(t, adminResourceID, event.ResourceID)
		require.Equal(t, entity.AuditActorCLI, event.Actor)
		require.Equal(t, entity.AuditCredentialNone, event.Credential)
		require.Nil(t, event.Before)

		after := requireSafeSnapshot(t, event.After, created.PasswordHash)
		require.Equal(t, adminSnapshot{}, after)
	})

	t.Run("updates the existing admin and records an update event", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		rec := audittest.New()
		existing := newTestAdmin(t, entity.DefaultPassword)
		existing.EnableAPIToken("api-token-id")
		oldHash := existing.PasswordHash

		repo.EXPECT().Get(cliContext()).Return(existing, nil).Once()
		repo.EXPECT().Save(cliContext(), mock.MatchedBy(func(admin *entity.Admin) bool {
			return admin == existing &&
				passwordMatches(admin.PasswordHash, testPassword) &&
				!admin.DefaultPassword &&
				admin.SessionVersion == 2 &&
				admin.APITokenID == "api-token-id"
		})).Return(nil).Once()

		err := NewResetPasswordUseCase(repo, discardLogger(), rec.Recorder).Execute(t.Context(), testPassword)

		require.NoError(t, err)

		event := rec.Repo.Last()
		require.NotNil(t, event)
		require.Len(t, rec.Repo.Events(), 1)
		require.Equal(t, entity.AuditUpdate, event.Action)
		require.Equal(t, entity.AuditAdmin, event.ResourceType)
		require.Equal(t, adminResourceID, event.ResourceID)
		require.Equal(t, entity.AuditActorCLI, event.Actor)
		require.Equal(t, entity.AuditCredentialNone, event.Credential)

		before := requireSafeSnapshot(t, event.Before, oldHash, "api-token-id")
		require.True(t, before.DefaultPassword)
		require.True(t, before.APITokenEnabled)

		after := requireSafeSnapshot(t, event.After, existing.PasswordHash, "api-token-id")
		require.False(t, after.DefaultPassword)
		require.True(t, after.APITokenEnabled)
	})

	t.Run("flags the default password when reset to it", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		rec := audittest.New()
		existing := newTestAdmin(t, testPassword)

		repo.EXPECT().Get(cliContext()).Return(existing, nil).Once()
		repo.EXPECT().Save(cliContext(), existing).Return(nil).Once()

		err := NewResetPasswordUseCase(repo, discardLogger(), rec.Recorder).Execute(t.Context(), entity.DefaultPassword)

		require.NoError(t, err)
		require.True(t, existing.DefaultPassword)
		require.True(t, passwordMatches(existing.PasswordHash, entity.DefaultPassword))

		after := requireSafeSnapshot(t, rec.Repo.Last().After, existing.PasswordHash)
		require.True(t, after.DefaultPassword)
	})

	t.Run("propagates the get error without recording", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		rec := audittest.New()
		dbErr := ipamerrors.NewInternalError("database down", nil)

		repo.EXPECT().Get(cliContext()).Return(nil, dbErr).Once()

		err := NewResetPasswordUseCase(repo, discardLogger(), rec.Recorder).Execute(t.Context(), testPassword)

		require.ErrorIs(t, err, dbErr)
		require.Empty(t, rec.Repo.Events())
	})

	t.Run("propagates the save error without recording", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		rec := audittest.New()
		dbErr := ipamerrors.NewInternalError("update failed", nil)

		repo.EXPECT().Get(cliContext()).Return(newTestAdmin(t, testPassword), nil).Once()
		repo.EXPECT().Save(cliContext(), mock.Anything).Return(dbErr).Once()

		err := NewResetPasswordUseCase(repo, discardLogger(), rec.Recorder).Execute(t.Context(), "new-config-password")

		require.ErrorIs(t, err, dbErr)
		require.Empty(t, rec.Repo.Events())
	})

	t.Run("fails without saving when the password cannot be hashed", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		rec := audittest.New()

		repo.EXPECT().Get(cliContext()).Return(newTestAdmin(t, testPassword), nil).Once()

		err := NewResetPasswordUseCase(repo, discardLogger(), rec.Recorder).Execute(t.Context(), strings.Repeat("x", 73))

		require.Error(t, err)
		require.Empty(t, rec.Repo.Events())
	})

	t.Run("propagates the audit insert error", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		rec := audittest.New()
		auditErr := ipamerrors.NewInternalError("audit insert failed", nil)
		rec.Repo.FailInsert(auditErr)

		repo.EXPECT().Get(cliContext()).Return(newTestAdmin(t, testPassword), nil).Once()
		repo.EXPECT().Save(cliContext(), mock.Anything).Return(nil).Once()

		err := NewResetPasswordUseCase(repo, discardLogger(), rec.Recorder).Execute(t.Context(), "new-config-password")

		require.ErrorIs(t, err, auditErr)
		require.Empty(t, rec.Repo.Events())
	})
}
