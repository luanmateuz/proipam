package auth

import (
	stdErrors "errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/usecase/audit/audittest"
	ipamerrors "github.com/luanmateuz/proipam/pkg/errors"
)

const newPassword = "brand-new-password"

func newChangePasswordUseCase(repo *mocks.AdminRepositoryMock, tokens *mocks.TokenServiceMock, rec *audittest.Recorder) *ChangePasswordUseCase {
	return NewChangePasswordUseCase(repo, tokens, testUsername, testTTL, discardLogger(), rec.Recorder)
}

func TestChangePasswordUseCase(t *testing.T) {
	t.Run("changes the password, revokes sessions, audits and returns a new session", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		tokens := mocks.NewTokenServiceMock(t)
		rec := audittest.New()
		ctx := withActor(t.Context(), entity.TokenSession)
		admin := newTestAdmin(t, entity.DefaultPassword)
		admin.EnableAPIToken("api-token-id")
		oldHash := admin.PasswordHash
		expiresAt := time.Now().Add(testTTL)

		repo.EXPECT().Get(ctx).Return(admin, nil).Once()
		repo.EXPECT().Save(ctx, mock.MatchedBy(func(saved *entity.Admin) bool {
			return saved == admin &&
				passwordMatches(saved.PasswordHash, newPassword) &&
				!passwordMatches(saved.PasswordHash, entity.DefaultPassword) &&
				!saved.DefaultPassword &&
				saved.SessionVersion == 2 &&
				saved.APITokenID == "api-token-id"
		})).Return(nil).Once()
		tokens.EXPECT().IssueSession(testUsername, 2, testTTL).Return("new-session", expiresAt, nil).Once()

		output, err := newChangePasswordUseCase(repo, tokens, rec).
			Execute(ctx, ChangePasswordInput{CurrentPassword: entity.DefaultPassword, NewPassword: newPassword})

		require.NoError(t, err)
		require.Equal(t, &SessionOutput{Token: "new-session", ExpiresAt: expiresAt}, output)
		require.False(t, admin.IsActiveSession(1), "the previous session version must be revoked")

		events := rec.Repo.Events()
		require.Len(t, events, 1)

		event := events[0]
		require.Equal(t, entity.AuditUpdate, event.Action)
		require.Equal(t, entity.AuditAdmin, event.ResourceType)
		require.Equal(t, adminResourceID, event.ResourceID)
		require.Equal(t, testUsername, event.Actor)
		require.Equal(t, entity.AuditCredentialSession, event.Credential)

		before := requireSafeSnapshot(t, event.Before, oldHash, "api-token-id")
		require.True(t, before.DefaultPassword)
		require.True(t, before.APITokenEnabled)

		after := requireSafeSnapshot(t, event.After, admin.PasswordHash, "api-token-id")
		require.False(t, after.DefaultPassword)
		require.True(t, after.APITokenEnabled)
	})

	for _, tc := range sessionRequired {
		t.Run("rejects a request "+tc.name, func(t *testing.T) {
			repo := mocks.NewAdminRepositoryMock(t)
			tokens := mocks.NewTokenServiceMock(t)
			rec := audittest.New()

			output, err := newChangePasswordUseCase(repo, tokens, rec).
				Execute(tc.ctx(t.Context()), ChangePasswordInput{CurrentPassword: testPassword, NewPassword: newPassword})

			require.Nil(t, output)
			tc.check(t, err)
			require.Zero(t, rec.Tx.Calls())
			require.Empty(t, rec.Repo.Events())
		})
	}

	invalid := []struct {
		name  string
		input ChangePasswordInput
		field string
	}{
		{
			name:  "wrong current password",
			input: ChangePasswordInput{CurrentPassword: "wrong-password", NewPassword: newPassword},
			field: "currentPassword",
		},
		{
			name:  "new password shorter than 8 bytes",
			input: ChangePasswordInput{CurrentPassword: testPassword, NewPassword: "short"},
			field: "password",
		},
		{
			name:  "new password longer than 72 bytes",
			input: ChangePasswordInput{CurrentPassword: testPassword, NewPassword: strings.Repeat("x", 73)},
			field: "password",
		},
		{
			// "proipam" has 7 bytes, so the default password can never be chosen again.
			name:  "default password as new password",
			input: ChangePasswordInput{CurrentPassword: testPassword, NewPassword: entity.DefaultPassword},
			field: "password",
		},
		{
			name:  "new password equal to the current one",
			input: ChangePasswordInput{CurrentPassword: testPassword, NewPassword: testPassword},
			field: "newPassword",
		},
	}

	for _, tc := range invalid {
		t.Run("rejects "+tc.name, func(t *testing.T) {
			repo := mocks.NewAdminRepositoryMock(t)
			tokens := mocks.NewTokenServiceMock(t)
			rec := audittest.New()
			ctx := withActor(t.Context(), entity.TokenSession)
			admin := newTestAdmin(t, testPassword)
			oldHash := admin.PasswordHash

			repo.EXPECT().Get(ctx).Return(admin, nil).Once()

			output, err := newChangePasswordUseCase(repo, tokens, rec).Execute(ctx, tc.input)

			require.Nil(t, output)
			var validationErr *ipamerrors.ValidationError
			require.ErrorAs(t, err, &validationErr)
			require.Equal(t, tc.field, validationErr.Field)
			require.Equal(t, oldHash, admin.PasswordHash)
			require.Equal(t, 1, admin.SessionVersion)
			require.Empty(t, rec.Repo.Events())
		})
	}

	t.Run("accepts the boundary lengths", func(t *testing.T) {
		for _, password := range []string{strings.Repeat("a", 8), strings.Repeat("b", 72)} {
			repo := mocks.NewAdminRepositoryMock(t)
			tokens := mocks.NewTokenServiceMock(t)
			rec := audittest.New()
			ctx := withActor(t.Context(), entity.TokenSession)

			repo.EXPECT().Get(ctx).Return(newTestAdmin(t, testPassword), nil).Once()
			repo.EXPECT().Save(ctx, mock.Anything).Return(nil).Once()
			tokens.EXPECT().IssueSession(testUsername, 2, testTTL).Return("session", time.Now(), nil).Once()

			_, err := newChangePasswordUseCase(repo, tokens, rec).
				Execute(ctx, ChangePasswordInput{CurrentPassword: testPassword, NewPassword: password})

			require.NoError(t, err, "length %d", len(password))
		}
	})

	t.Run("propagates the get error", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		tokens := mocks.NewTokenServiceMock(t)
		rec := audittest.New()
		ctx := withActor(t.Context(), entity.TokenSession)
		dbErr := ipamerrors.NewInternalError("database down", nil)

		repo.EXPECT().Get(ctx).Return(nil, dbErr).Once()

		output, err := newChangePasswordUseCase(repo, tokens, rec).
			Execute(ctx, ChangePasswordInput{CurrentPassword: testPassword, NewPassword: newPassword})

		require.Nil(t, output)
		require.ErrorIs(t, err, dbErr)
		require.Empty(t, rec.Repo.Events())
	})

	t.Run("propagates the save error without auditing or issuing a session", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		tokens := mocks.NewTokenServiceMock(t)
		rec := audittest.New()
		ctx := withActor(t.Context(), entity.TokenSession)
		dbErr := ipamerrors.NewInternalError("update failed", nil)

		repo.EXPECT().Get(ctx).Return(newTestAdmin(t, testPassword), nil).Once()
		repo.EXPECT().Save(ctx, mock.Anything).Return(dbErr).Once()

		output, err := newChangePasswordUseCase(repo, tokens, rec).
			Execute(ctx, ChangePasswordInput{CurrentPassword: testPassword, NewPassword: newPassword})

		require.Nil(t, output)
		require.ErrorIs(t, err, dbErr)
		require.Empty(t, rec.Repo.Events())
	})

	t.Run("propagates the audit insert error without issuing a session", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		tokens := mocks.NewTokenServiceMock(t)
		rec := audittest.New()
		ctx := withActor(t.Context(), entity.TokenSession)
		auditErr := ipamerrors.NewInternalError("audit insert failed", nil)
		rec.Repo.FailInsert(auditErr)

		repo.EXPECT().Get(ctx).Return(newTestAdmin(t, testPassword), nil).Once()
		repo.EXPECT().Save(ctx, mock.Anything).Return(nil).Once()

		output, err := newChangePasswordUseCase(repo, tokens, rec).
			Execute(ctx, ChangePasswordInput{CurrentPassword: testPassword, NewPassword: newPassword})

		require.Nil(t, output)
		require.ErrorIs(t, err, auditErr)
	})

	t.Run("wraps the session issue error as internal after the change is committed", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		tokens := mocks.NewTokenServiceMock(t)
		rec := audittest.New()
		ctx := withActor(t.Context(), entity.TokenSession)
		signErr := stdErrors.New("sign failed")

		repo.EXPECT().Get(ctx).Return(newTestAdmin(t, testPassword), nil).Once()
		repo.EXPECT().Save(ctx, mock.Anything).Return(nil).Once()
		tokens.EXPECT().IssueSession(testUsername, 2, testTTL).Return("", time.Time{}, signErr).Once()

		output, err := newChangePasswordUseCase(repo, tokens, rec).
			Execute(ctx, ChangePasswordInput{CurrentPassword: testPassword, NewPassword: newPassword})

		require.Nil(t, output)
		requireErrorAs[*ipamerrors.InternalError](t, err)
		require.ErrorIs(t, err, signErr)
		require.Len(t, rec.Repo.Events(), 1)
	})
}
