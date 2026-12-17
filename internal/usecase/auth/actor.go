package auth

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/usecase/actor"
	"github.com/luanmateuz/proipam/pkg/errors"
)

// requireSession lets only a login session.
func requireSession(ctx context.Context) error {
	author, ok := actor.From(ctx)
	if !ok {
		return errors.NewUnauthorizedError("authentication required")
	}

	if author.TokenType != entity.TokenSession {
		return errors.NewForbiddenError("this operation requires a login session, the API Token is not allowed")
	}

	return nil
}
