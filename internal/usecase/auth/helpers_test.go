package auth

import (
	"context"
	"encoding/json"
	"log/slog"
	"maps"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/usecase/actor"
)

const (
	testUsername = "admin"
	testPassword = "current-password"
	testTTL      = 2 * time.Hour
)

var testSigningKey = []byte("0123456789abcdef0123456789abcdef")

func TestMain(m *testing.M) {
	previous := bcryptCost
	bcryptCost = bcrypt.MinCost

	code := m.Run()

	bcryptCost = previous

	os.Exit(code)
}

func discardLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

func newTestAdmin(t *testing.T, password string) *entity.Admin {
	t.Helper()

	hash, err := hashPassword(password)
	require.NoError(t, err)

	return entity.NewAdmin(hash, password == entity.DefaultPassword, slices.Clone(testSigningKey))
}

func withActor(ctx context.Context, tokenType entity.TokenType) context.Context {
	return actor.With(ctx, entity.Actor{Username: testUsername, TokenType: tokenType})
}

func cliContext() any {
	return mock.MatchedBy(func(ctx context.Context) bool {
		author, ok := actor.From(ctx)
		return ok && author.Username == entity.AuditActorCLI && author.TokenType == ""
	})
}

func requireErrorAs[T error](t *testing.T, err error) {
	t.Helper()

	var target T
	require.ErrorAs(t, err, &target)
}

func requireSafeSnapshot(t *testing.T, raw json.RawMessage, secrets ...string) adminSnapshot {
	t.Helper()

	require.NotEmpty(t, raw)

	var fields map[string]any
	require.NoError(t, json.Unmarshal(raw, &fields))
	require.Equal(t, []string{"apiTokenCreatedAt", "apiTokenEnabled", "defaultPassword"}, slices.Sorted(maps.Keys(fields)))

	for _, secret := range secrets {
		if secret != "" {
			require.NotContains(t, string(raw), secret)
		}
	}

	var snapshot adminSnapshot
	require.NoError(t, json.Unmarshal(raw, &snapshot))

	return snapshot
}
