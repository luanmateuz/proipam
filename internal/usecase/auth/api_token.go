package auth

import (
	"context"
	"log/slog"
	"time"

	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/pkg/errors"
)

type GenerateAPITokenOutput struct {
	// Token is only returned here, it is never stored.
	Token     string
	CreatedAt time.Time
}

// GenerateAPITokenUseCase creates the API Token, revoking the previous one.
type GenerateAPITokenUseCase struct {
	adminRepo ports.AdminRepository
	tokens    ports.TokenService
	username  string
	logger    *slog.Logger
}

func NewGenerateAPITokenUseCase(adminRepo ports.AdminRepository, tokens ports.TokenService, username string, logger *slog.Logger) *GenerateAPITokenUseCase {
	return &GenerateAPITokenUseCase{
		adminRepo: adminRepo,
		tokens:    tokens,
		username:  username,
		logger:    logger,
	}
}

func (uc *GenerateAPITokenUseCase) Execute(ctx context.Context) (*GenerateAPITokenOutput, error) {
	if err := requireSession(ctx); err != nil {
		return nil, err
	}

	admin, err := uc.adminRepo.Get(ctx)
	if err != nil {
		return nil, err
	}

	id, err := randomID(apiTokenIDBytes)
	if err != nil {
		return nil, err
	}

	token, err := uc.tokens.IssueAPI(uc.username, id)
	if err != nil {
		return nil, errors.NewInternalError("failed to issue the api token", err)
	}

	replaced := admin.HasAPIToken()
	admin.EnableAPIToken(id)

	if err := uc.adminRepo.Save(ctx, admin); err != nil {
		return nil, err
	}

	uc.logger.LogAttrs(ctx, slog.LevelInfo, "api token generated", slog.Bool("replaced_previous", replaced))

	return &GenerateAPITokenOutput{
		Token:     token,
		CreatedAt: *admin.APITokenCreatedAt,
	}, nil
}

// DisableAPITokenUseCase revokes the API Token.
type DisableAPITokenUseCase struct {
	adminRepo ports.AdminRepository
	logger    *slog.Logger
}

func NewDisabledAPITokenUseCase(adminRepo ports.AdminRepository, logger *slog.Logger) *DisableAPITokenUseCase {
	return &DisableAPITokenUseCase{
		adminRepo: adminRepo,
		logger:    logger.With(slog.String("component", "auth")),
	}
}

func (uc *DisableAPITokenUseCase) Execute(ctx context.Context) error {
	if err := requireSession(ctx); err != nil {
		return err
	}

	admin, err := uc.adminRepo.Get(ctx)
	if err != nil {
		return err
	}

	if !admin.HasAPIToken() {
		return nil
	}

	admin.DisableAPIToken()

	if err := uc.adminRepo.Save(ctx, admin); err != nil {
		return err
	}

	uc.logger.LogAttrs(ctx, slog.LevelInfo, "api token disabled")

	return nil
}
