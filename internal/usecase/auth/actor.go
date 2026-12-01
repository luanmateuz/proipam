package auth

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/pkg/errors"
)

type actorKey struct{}

// WithActor returns a copy of ctx carrying the authenticated administrator.
func WithActor(ctx context.Context, actor entity.Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, actor)
}

// ActorFrom returns the authenticated administrator of ctx, if any.
func ActorFrom(ctx context.Context) (entity.Actor, bool) {
	actor, ok := ctx.Value(actorKey{}).(entity.Actor)
	return actor, ok
}

// requireSession lets only a login session.
func requireSession(ctx context.Context) error {
	actor, ok := ActorFrom(ctx)
	if !ok {
		return errors.NewUnauthorizedError("authentication required")
	}

	if actor.TokenType != entity.TokenSession {
		return errors.NewForbiddenError("this operation requires a login session, the API Token is not allowed")
	}

	return nil
}
