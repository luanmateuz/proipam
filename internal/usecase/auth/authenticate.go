package auth

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/pkg/errors"
)

type AuthenticateUseCase struct {
	adminRepo ports.AdminRepository
	tokens    ports.TokenService
	username  string
}

func NewAuthenticateUseCase(adminRepo ports.AdminRepository, tokens ports.TokenService, username string) *AuthenticateUseCase {
	return &AuthenticateUseCase{
		adminRepo: adminRepo,
		tokens:    tokens,
		username:  username,
	}
}

func (uc *AuthenticateUseCase) Execute(ctx context.Context, token string) (*entity.Actor, error) {
	claims, err := uc.tokens.Parse(token)
	if err != nil {
		return nil, err
	}

	if claims.Subject != uc.username {
		return nil, errors.NewUnauthorizedError("invalid token")
	}

	admin, err := uc.adminRepo.Get(ctx)
	if err != nil {
		return nil, err
	}

	switch claims.Type {
	case entity.TokenSession:
		if !admin.IsActiveSession(claims.SessionVersion) {
			return nil, errors.NewUnauthorizedError("session revoked")
		}
	case entity.TokenAPI:
		if !admin.IsActiveAPIToken(claims.ID) {
			return nil, errors.NewUnauthorizedError("api token revoked")
		}
	default:
		return nil, errors.NewUnauthorizedError("invalid token")
	}

	return &entity.Actor{Username: uc.username, TokenType: claims.Type}, nil
}
