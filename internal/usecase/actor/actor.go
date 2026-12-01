package actor

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
)

type key struct{}

// With returns a copy of ctx carrying the author of the request.
func With(ctx context.Context, actor entity.Actor) context.Context {
	return context.WithValue(ctx, key{}, actor)
}

// From returns the author of the request carried by ctx, if any.
func From(ctx context.Context) (entity.Actor, bool) {
	actor, ok := ctx.Value(key{}).(entity.Actor)
	return actor, ok
}
