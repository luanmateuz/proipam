package auth

import (
	"encoding/hex"
	stdErrors "errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/usecase/audit/audittest"
	ipamerrors "github.com/luanmateuz/proipam/pkg/errors"
)

func validTokenID() any {
	return mock.MatchedBy(func(id string) bool {
		decoded, err := hex.DecodeString(id)
		return err == nil && len(decoded) == apiTokenIDBytes
	})
}

func TestGenerateAPITokenUseCase(t *testing.T) {
	t.Run("enables a new api token and audits it", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		tokens := mocks.NewTokenServiceMock(t)
		rec := audittest.New()
		ctx := withActor(t.Context(), entity.TokenSession)
		admin := newTestAdmin(t, testPassword)

		var issuedID string

		repo.EXPECT().Get(ctx).Return(admin, nil).Once()
		tokens.EXPECT().IssueAPI(testUsername, validTokenID()).
			Run(func(_, id string) { issuedID = id }).
			Return("api-jwt", nil).Once()
		repo.EXPECT().Save(ctx, mock.MatchedBy(func(saved *entity.Admin) bool {
			return saved == admin && saved.APITokenID == issuedID && saved.APITokenCreatedAt != nil
		})).Return(nil).Once()

		output, err := NewGenerateAPITokenUseCase(repo, tokens, testUsername, discardLogger(), rec.Recorder).Execute(ctx)

		require.NoError(t, err)
		require.Equal(t, "api-jwt", output.Token)
		require.Equal(t, *admin.APITokenCreatedAt, output.CreatedAt)
		require.True(t, admin.IsActiveAPIToken(issuedID))
		require.Equal(t, 1, admin.SessionVersion, "sessions must stay valid")

		events := rec.Repo.Events()
		require.Len(t, events, 1)

		event := events[0]
		require.Equal(t, entity.AuditUpdate, event.Action)
		require.Equal(t, entity.AuditAdmin, event.ResourceType)
		require.Equal(t, adminResourceID, event.ResourceID)
		require.Equal(t, testUsername, event.Actor)
		require.Equal(t, entity.AuditCredentialSession, event.Credential)

		before := requireSafeSnapshot(t, event.Before, admin.PasswordHash, issuedID, "api-jwt")
		require.False(t, before.APITokenEnabled)
		require.Nil(t, before.APITokenCreatedAt)

		after := requireSafeSnapshot(t, event.After, admin.PasswordHash, issuedID, "api-jwt")
		require.True(t, after.APITokenEnabled)
		require.NotNil(t, after.APITokenCreatedAt)
		require.True(t, admin.APITokenCreatedAt.Equal(*after.APITokenCreatedAt))
	})

	t.Run("replaces the previous api token", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		tokens := mocks.NewTokenServiceMock(t)
		rec := audittest.New()
		ctx := withActor(t.Context(), entity.TokenSession)
		admin := newTestAdmin(t, testPassword)
		admin.EnableAPIToken("old-token-id")

		repo.EXPECT().Get(ctx).Return(admin, nil).Once()
		tokens.EXPECT().IssueAPI(testUsername, validTokenID()).Return("api-jwt", nil).Once()
		repo.EXPECT().Save(ctx, admin).Return(nil).Once()

		_, err := NewGenerateAPITokenUseCase(repo, tokens, testUsername, discardLogger(), rec.Recorder).Execute(ctx)

		require.NoError(t, err)
		require.True(t, admin.HasAPIToken())
		require.False(t, admin.IsActiveAPIToken("old-token-id"))

		before := requireSafeSnapshot(t, rec.Repo.Last().Before, "old-token-id", admin.APITokenID)
		require.True(t, before.APITokenEnabled)
	})

	for _, tc := range sessionRequired {
		t.Run("rejects a request "+tc.name, func(t *testing.T) {
			repo := mocks.NewAdminRepositoryMock(t)
			tokens := mocks.NewTokenServiceMock(t)
			rec := audittest.New()

			output, err := NewGenerateAPITokenUseCase(repo, tokens, testUsername, discardLogger(), rec.Recorder).
				Execute(tc.ctx(t.Context()))

			require.Nil(t, output)
			tc.check(t, err)
			require.Zero(t, rec.Tx.Calls())
		})
	}

	t.Run("propagates the get error", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		tokens := mocks.NewTokenServiceMock(t)
		rec := audittest.New()
		ctx := withActor(t.Context(), entity.TokenSession)
		dbErr := ipamerrors.NewInternalError("database down", nil)

		repo.EXPECT().Get(ctx).Return(nil, dbErr).Once()

		output, err := NewGenerateAPITokenUseCase(repo, tokens, testUsername, discardLogger(), rec.Recorder).Execute(ctx)

		require.Nil(t, output)
		require.ErrorIs(t, err, dbErr)
		require.Empty(t, rec.Repo.Events())
	})

	t.Run("wraps the issue error as internal and keeps the previous token", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		tokens := mocks.NewTokenServiceMock(t)
		rec := audittest.New()
		ctx := withActor(t.Context(), entity.TokenSession)
		admin := newTestAdmin(t, testPassword)
		admin.EnableAPIToken("old-token-id")
		signErr := stdErrors.New("sign failed")

		repo.EXPECT().Get(ctx).Return(admin, nil).Once()
		tokens.EXPECT().IssueAPI(testUsername, validTokenID()).Return("", signErr).Once()

		output, err := NewGenerateAPITokenUseCase(repo, tokens, testUsername, discardLogger(), rec.Recorder).Execute(ctx)

		require.Nil(t, output)
		requireErrorAs[*ipamerrors.InternalError](t, err)
		require.ErrorIs(t, err, signErr)
		require.True(t, admin.IsActiveAPIToken("old-token-id"))
		require.Empty(t, rec.Repo.Events())
	})

	t.Run("propagates the save error without auditing", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		tokens := mocks.NewTokenServiceMock(t)
		rec := audittest.New()
		ctx := withActor(t.Context(), entity.TokenSession)
		dbErr := ipamerrors.NewInternalError("update failed", nil)

		repo.EXPECT().Get(ctx).Return(newTestAdmin(t, testPassword), nil).Once()
		tokens.EXPECT().IssueAPI(testUsername, validTokenID()).Return("api-jwt", nil).Once()
		repo.EXPECT().Save(ctx, mock.Anything).Return(dbErr).Once()

		output, err := NewGenerateAPITokenUseCase(repo, tokens, testUsername, discardLogger(), rec.Recorder).Execute(ctx)

		require.Nil(t, output)
		require.ErrorIs(t, err, dbErr)
		require.Empty(t, rec.Repo.Events())
	})

	t.Run("propagates the audit insert error", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		tokens := mocks.NewTokenServiceMock(t)
		rec := audittest.New()
		ctx := withActor(t.Context(), entity.TokenSession)
		auditErr := ipamerrors.NewInternalError("audit insert failed", nil)
		rec.Repo.FailInsert(auditErr)

		repo.EXPECT().Get(ctx).Return(newTestAdmin(t, testPassword), nil).Once()
		tokens.EXPECT().IssueAPI(testUsername, validTokenID()).Return("api-jwt", nil).Once()
		repo.EXPECT().Save(ctx, mock.Anything).Return(nil).Once()

		output, err := NewGenerateAPITokenUseCase(repo, tokens, testUsername, discardLogger(), rec.Recorder).Execute(ctx)

		require.Nil(t, output)
		require.ErrorIs(t, err, auditErr)
	})
}

func TestDisableAPITokenUseCase(t *testing.T) {
	t.Run("disables the api token and audits it", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		rec := audittest.New()
		ctx := withActor(t.Context(), entity.TokenSession)
		admin := newTestAdmin(t, testPassword)
		admin.EnableAPIToken("token-id")

		repo.EXPECT().Get(ctx).Return(admin, nil).Once()
		repo.EXPECT().Save(ctx, mock.MatchedBy(func(saved *entity.Admin) bool {
			return saved == admin && saved.APITokenID == "" && saved.APITokenCreatedAt == nil
		})).Return(nil).Once()

		err := NewDisabledAPITokenUseCase(repo, discardLogger(), rec.Recorder).Execute(ctx)

		require.NoError(t, err)
		require.False(t, admin.HasAPIToken())
		require.Equal(t, 1, admin.SessionVersion, "sessions must stay valid")

		events := rec.Repo.Events()
		require.Len(t, events, 1)

		event := events[0]
		require.Equal(t, entity.AuditUpdate, event.Action)
		require.Equal(t, entity.AuditAdmin, event.ResourceType)
		require.Equal(t, adminResourceID, event.ResourceID)
		require.Equal(t, testUsername, event.Actor)
		require.Equal(t, entity.AuditCredentialSession, event.Credential)

		before := requireSafeSnapshot(t, event.Before, admin.PasswordHash, "token-id")
		require.True(t, before.APITokenEnabled)
		require.NotNil(t, before.APITokenCreatedAt)

		after := requireSafeSnapshot(t, event.After, admin.PasswordHash, "token-id")
		require.False(t, after.APITokenEnabled)
		require.Nil(t, after.APITokenCreatedAt)
	})

	t.Run("does nothing when no api token is active", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		rec := audittest.New()
		ctx := withActor(t.Context(), entity.TokenSession)

		repo.EXPECT().Get(ctx).Return(newTestAdmin(t, testPassword), nil).Once()

		err := NewDisabledAPITokenUseCase(repo, discardLogger(), rec.Recorder).Execute(ctx)

		require.NoError(t, err)
		require.Equal(t, 1, rec.Tx.Calls())
		require.Empty(t, rec.Repo.Events())
	})

	for _, tc := range sessionRequired {
		t.Run("rejects a request "+tc.name, func(t *testing.T) {
			repo := mocks.NewAdminRepositoryMock(t)
			rec := audittest.New()

			err := NewDisabledAPITokenUseCase(repo, discardLogger(), rec.Recorder).Execute(tc.ctx(t.Context()))

			tc.check(t, err)
			require.Zero(t, rec.Tx.Calls())
		})
	}

	t.Run("propagates the get error", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		rec := audittest.New()
		ctx := withActor(t.Context(), entity.TokenSession)
		dbErr := ipamerrors.NewInternalError("database down", nil)

		repo.EXPECT().Get(ctx).Return(nil, dbErr).Once()

		err := NewDisabledAPITokenUseCase(repo, discardLogger(), rec.Recorder).Execute(ctx)

		require.ErrorIs(t, err, dbErr)
		require.Empty(t, rec.Repo.Events())
	})

	t.Run("propagates the save error without auditing", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		rec := audittest.New()
		ctx := withActor(t.Context(), entity.TokenSession)
		admin := newTestAdmin(t, testPassword)
		admin.EnableAPIToken("token-id")
		dbErr := ipamerrors.NewInternalError("update failed", nil)

		repo.EXPECT().Get(ctx).Return(admin, nil).Once()
		repo.EXPECT().Save(ctx, admin).Return(dbErr).Once()

		err := NewDisabledAPITokenUseCase(repo, discardLogger(), rec.Recorder).Execute(ctx)

		require.ErrorIs(t, err, dbErr)
		require.Empty(t, rec.Repo.Events())
	})

	t.Run("propagates the audit insert error", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		rec := audittest.New()
		ctx := withActor(t.Context(), entity.TokenSession)
		admin := newTestAdmin(t, testPassword)
		admin.EnableAPIToken("token-id")
		auditErr := ipamerrors.NewInternalError("audit insert failed", nil)
		rec.Repo.FailInsert(auditErr)

		repo.EXPECT().Get(ctx).Return(admin, nil).Once()
		repo.EXPECT().Save(ctx, admin).Return(nil).Once()

		err := NewDisabledAPITokenUseCase(repo, discardLogger(), rec.Recorder).Execute(ctx)

		require.ErrorIs(t, err, auditErr)
	})
}
