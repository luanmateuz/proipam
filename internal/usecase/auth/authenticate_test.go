package auth

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/ports"
	ipamerrors "github.com/luanmateuz/proipam/pkg/errors"
)

func TestAuthenticateUseCase(t *testing.T) {
	const token = "signed-token"

	accepted := []struct {
		name   string
		claims ports.TokenClaims
		admin  func(*entity.Admin)
		want   entity.Actor
	}{
		{
			name:   "active session",
			claims: ports.TokenClaims{Type: entity.TokenSession, Subject: testUsername, SessionVersion: 4},
			admin:  func(a *entity.Admin) { a.SessionVersion = 4 },
			want:   entity.Actor{Username: testUsername, TokenType: entity.TokenSession},
		},
		{
			name:   "active api token",
			claims: ports.TokenClaims{Type: entity.TokenAPI, Subject: testUsername, ID: "token-id"},
			admin:  func(a *entity.Admin) { a.EnableAPIToken("token-id") },
			want:   entity.Actor{Username: testUsername, TokenType: entity.TokenAPI},
		},
	}

	for _, tc := range accepted {
		t.Run("accepts "+tc.name, func(t *testing.T) {
			repo := mocks.NewAdminRepositoryMock(t)
			tokens := mocks.NewTokenServiceMock(t)
			ctx := t.Context()
			admin := newTestAdmin(t, testPassword)
			tc.admin(admin)

			tokens.EXPECT().Parse(token).Return(&tc.claims, nil).Once()
			repo.EXPECT().Get(ctx).Return(admin, nil).Once()

			got, err := NewAuthenticateUseCase(repo, tokens, testUsername).Execute(ctx, token)

			require.NoError(t, err)
			require.Equal(t, &tc.want, got)
		})
	}

	rejected := []struct {
		name   string
		claims ports.TokenClaims
		admin  func(*entity.Admin)
	}{
		{
			name:   "revoked session version",
			claims: ports.TokenClaims{Type: entity.TokenSession, Subject: testUsername, SessionVersion: 1},
			admin:  func(a *entity.Admin) { a.SessionVersion = 2 },
		},
		{
			name:   "replaced api token",
			claims: ports.TokenClaims{Type: entity.TokenAPI, Subject: testUsername, ID: "old-id"},
			admin:  func(a *entity.Admin) { a.EnableAPIToken("new-id") },
		},
		{
			name:   "disabled api token",
			claims: ports.TokenClaims{Type: entity.TokenAPI, Subject: testUsername, ID: "token-id"},
			admin:  func(a *entity.Admin) { a.EnableAPIToken("token-id"); a.DisableAPIToken() },
		},
		{
			name:   "api token without id when none is active",
			claims: ports.TokenClaims{Type: entity.TokenAPI, Subject: testUsername, ID: ""},
			admin:  func(*entity.Admin) {},
		},
		{
			name:   "unknown token type",
			claims: ports.TokenClaims{Type: entity.TokenType("refresh"), Subject: testUsername, SessionVersion: 1},
			admin:  func(*entity.Admin) {},
		},
		{
			name:   "empty token type",
			claims: ports.TokenClaims{Subject: testUsername, SessionVersion: 1},
			admin:  func(*entity.Admin) {},
		},
	}

	for _, tc := range rejected {
		t.Run("rejects "+tc.name, func(t *testing.T) {
			repo := mocks.NewAdminRepositoryMock(t)
			tokens := mocks.NewTokenServiceMock(t)
			ctx := t.Context()
			admin := newTestAdmin(t, testPassword)
			tc.admin(admin)

			tokens.EXPECT().Parse(token).Return(&tc.claims, nil).Once()
			repo.EXPECT().Get(ctx).Return(admin, nil).Once()

			got, err := NewAuthenticateUseCase(repo, tokens, testUsername).Execute(ctx, token)

			require.Nil(t, got)
			requireErrorAs[*ipamerrors.UnauthorizedError](t, err)
		})
	}

	t.Run("rejects a subject different from the configured username", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		tokens := mocks.NewTokenServiceMock(t)
		ctx := t.Context()

		tokens.EXPECT().Parse(token).
			Return(&ports.TokenClaims{Type: entity.TokenSession, Subject: "root", SessionVersion: 1}, nil).Once()

		got, err := NewAuthenticateUseCase(repo, tokens, testUsername).Execute(ctx, token)

		require.Nil(t, got)
		requireErrorAs[*ipamerrors.UnauthorizedError](t, err)
	})

	t.Run("propagates the parse error", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		tokens := mocks.NewTokenServiceMock(t)
		ctx := t.Context()
		parseErr := ipamerrors.NewUnauthorizedError("token expired")

		tokens.EXPECT().Parse(token).Return(nil, parseErr).Once()

		got, err := NewAuthenticateUseCase(repo, tokens, testUsername).Execute(ctx, token)

		require.Nil(t, got)
		require.ErrorIs(t, err, parseErr)
	})

	t.Run("propagates the repository error", func(t *testing.T) {
		repo := mocks.NewAdminRepositoryMock(t)
		tokens := mocks.NewTokenServiceMock(t)
		ctx := t.Context()
		dbErr := ipamerrors.NewInternalError("database down", nil)

		tokens.EXPECT().Parse(token).
			Return(&ports.TokenClaims{Type: entity.TokenSession, Subject: testUsername, SessionVersion: 1}, nil).Once()
		repo.EXPECT().Get(ctx).Return(nil, dbErr).Once()

		got, err := NewAuthenticateUseCase(repo, tokens, testUsername).Execute(ctx, token)

		require.Nil(t, got)
		require.ErrorIs(t, err, dbErr)
	})
}
