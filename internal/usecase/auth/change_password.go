package auth

import (
	"context"
	"log/slog"
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/internal/usecase/audit"
	"github.com/luanmateuz/proipam/pkg/errors"
)

type ChangePasswordInput struct {
	CurrentPassword string
	NewPassword     string
}

type ChangePasswordUseCase struct {
	adminRepo  ports.AdminRepository
	tokens     ports.TokenService
	username   string
	sessionTTL time.Duration
	logger     *slog.Logger
	audit      *audit.Recorder
}

func NewChangePasswordUseCase(adminRepo ports.AdminRepository, tokens ports.TokenService, username string, sessionTTL time.Duration, logger *slog.Logger, recorder *audit.Recorder) *ChangePasswordUseCase {
	return &ChangePasswordUseCase{
		adminRepo:  adminRepo,
		tokens:     tokens,
		username:   username,
		sessionTTL: sessionTTL,
		logger:     logger.With(slog.String("component", "auth")),
		audit:      recorder,
	}
}

func (uc *ChangePasswordUseCase) Execute(ctx context.Context, input ChangePasswordInput) (*SessionOutput, error) {
	if err := requireSession(ctx); err != nil {
		return nil, err
	}

	var admin *entity.Admin

	err := uc.audit.Run(ctx, func(ctx context.Context) (*entity.AuditEvent, error) {
		var err error

		admin, err = uc.adminRepo.Get(ctx)
		if err != nil {
			return nil, err
		}

		before, err := audit.Snapshot(snapshotAdmin(admin))
		if err != nil {
			return nil, err
		}

		if !passwordMatches(admin.PasswordHash, input.CurrentPassword) {
			return nil, errors.NewValidationError("currentPassword", "the current password is incorrect")
		}

		if err := entity.ValidatePassword(input.NewPassword); err != nil {
			return nil, err
		}

		if passwordMatches(admin.PasswordHash, input.NewPassword) {
			return nil, errors.NewValidationError("newPassword", "the new password must differ from the current one")
		}

		hash, err := hashPassword(input.NewPassword)
		if err != nil {
			return nil, err
		}

		admin.SetPassword(hash, input.NewPassword == "proipam")

		if err := uc.adminRepo.Save(ctx, admin); err != nil {
			return nil, err
		}

		return audit.Updated(entity.AuditAdmin, adminResourceID, before, snapshotAdmin(admin))
	})
	if err != nil {
		return nil, err
	}

	uc.logger.LogAttrs(ctx, slog.LevelInfo, "administrator password changed, every session was revoked")

	token, expiresAt, err := uc.tokens.IssueSession(uc.username, admin.SessionVersion, uc.sessionTTL)
	if err != nil {
		return nil, errors.NewInternalError("failed to issue the session token", err)
	}

	return &SessionOutput{Token: token, ExpiresAt: expiresAt}, nil
}
