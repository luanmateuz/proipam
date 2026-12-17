package auth

import (
	"context"
	"crypto/subtle"
	"time"

	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/pkg/errors"
)

type LoginInput struct {
	Username string
	Password string
}

type SessionOutput struct {
	Token     string
	ExpiresAt time.Time
}

type LoginUseCase struct {
	adminRepo  ports.AdminRepository
	tokens     ports.TokenService
	username   string
	sessionTTL time.Duration
}

func NewLoginUseCase(adminRepo ports.AdminRepository, tokens ports.TokenService, username string, sessionTTL time.Duration) *LoginUseCase {
	return &LoginUseCase{
		adminRepo:  adminRepo,
		tokens:     tokens,
		username:   username,
		sessionTTL: sessionTTL,
	}
}

func (uc *LoginUseCase) Execute(ctx context.Context, input LoginInput) (*SessionOutput, error) {
	admin, err := uc.adminRepo.Get(ctx)
	if err != nil {
		return nil, err
	}

	usernameMatches := subtle.ConstantTimeCompare([]byte(input.Username), []byte(uc.username)) == 1
	passwordOK := passwordMatches(admin.PasswordHash, input.Password)

	if !usernameMatches || !passwordOK {
		return nil, errors.NewUnauthorizedError("invalid username or password")
	}

	token, expiresAt, err := uc.tokens.IssueSession(uc.username, admin.SessionVersion, uc.sessionTTL)
	if err != nil {
		return nil, errors.NewInternalError("failed to issue the session token", err)
	}

	return &SessionOutput{Token: token, ExpiresAt: expiresAt}, nil
}
