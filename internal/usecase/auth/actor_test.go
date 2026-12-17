package auth

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/usecase/actor"
	ipamerrors "github.com/luanmateuz/proipam/pkg/errors"
)

var sessionRequired = []struct {
	name  string
	ctx   func(context.Context) context.Context
	check func(*testing.T, error)
}{
	{
		name:  "without actor",
		ctx:   func(ctx context.Context) context.Context { return ctx },
		check: func(t *testing.T, err error) { requireErrorAs[*ipamerrors.UnauthorizedError](t, err) },
	},
	{
		name:  "with an api token",
		ctx:   func(ctx context.Context) context.Context { return withActor(ctx, entity.TokenAPI) },
		check: func(t *testing.T, err error) { requireErrorAs[*ipamerrors.ForbiddenError](t, err) },
	},
	{
		name: "with the cli actor",
		ctx: func(ctx context.Context) context.Context {
			return actor.With(ctx, entity.Actor{Username: entity.AuditActorCLI})
		},
		check: func(t *testing.T, err error) { requireErrorAs[*ipamerrors.ForbiddenError](t, err) },
	},
}

func TestRequireSession(t *testing.T) {
	t.Run("accepts a login session", func(t *testing.T) {
		require.NoError(t, requireSession(withActor(t.Context(), entity.TokenSession)))
	})

	for _, tc := range sessionRequired {
		t.Run("rejects a request "+tc.name, func(t *testing.T) {
			tc.check(t, requireSession(tc.ctx(t.Context())))
		})
	}
}
