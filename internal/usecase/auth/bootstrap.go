package auth

import (
	"context"
	stdErrors "errors"
	"log/slog"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/internal/usecase/audit"
	"github.com/luanmateuz/proipam/pkg/errors"
)

type BootstrapUseCase struct {
	adminRepo ports.AdminRepository
	logger    *slog.Logger
}

func NewBoostrapUseCase(adminRepo ports.AdminRepository, logger *slog.Logger) *BootstrapUseCase {
	return &BootstrapUseCase{adminRepo: adminRepo, logger: logger}
}

func (uc *BootstrapUseCase) Execute(ctx context.Context, configPassword string) (*entity.Admin, error) {
	admin, created, err := ensureAdmin(ctx, uc.adminRepo, configPassword)
	if err != nil {
		return nil, err
	}

	if created {
		uc.logger.LogAttrs(ctx, slog.LevelInfo, "administrator created with the password of the config file")
	} else if !passwordMatches(admin.PasswordHash, configPassword) {
		uc.logger.LogAttrs(ctx, slog.LevelWarn, "auth.password differs from the administrator password and is ignored, run with --reset-password to restore it")
	}

	if admin.DefaultPassword {
		uc.logger.LogAttrs(ctx, slog.LevelWarn, "the administrator is using the default password, change it in the interface")
	}

	return admin, nil
}

type ResetPasswordUseCase struct {
	adminRepo ports.AdminRepository
	logger    *slog.Logger
	audit     *audit.Recorder
}

func NewResetPasswordUseCase(adminRepo ports.AdminRepository, logger *slog.Logger, recorder *audit.Recorder) *ResetPasswordUseCase {
	return &ResetPasswordUseCase{
		adminRepo: adminRepo,
		logger:    logger,
		audit:     recorder,
	}
}

func (uc *ResetPasswordUseCase) Execute(ctx context.Context, configPassword string) error {
	ctx = audit.CLIContext(ctx)

	err := uc.audit.Run(ctx, func(ctx context.Context) (*entity.AuditEvent, error) {
		admin, created, err := ensureAdmin(ctx, uc.adminRepo, configPassword)
		if err != nil {
			return nil, err
		}

		if created {
			return audit.Created(entity.AuditAdmin, adminResourceID, snapshotAdmin(admin))
		}

		before, err := audit.Snapshot(snapshotAdmin(admin))
		if err != nil {
			return nil, err
		}

		hash, err := hashPassword(configPassword)
		if err != nil {
			return nil, err
		}

		admin.SetPassword(hash, configPassword == "proipam")

		if err := uc.adminRepo.Save(ctx, admin); err != nil {
			return nil, err
		}

		return audit.Updated(entity.AuditAdmin, adminResourceID, before, snapshotAdmin(admin))
	})
	if err != nil {
		return err
	}

	uc.logger.LogAttrs(ctx, slog.LevelInfo, "administrator password reset to the password of the config file")

	return nil
}

func ensureAdmin(ctx context.Context, adminRepo ports.AdminRepository, password string) (*entity.Admin, bool, error) {
	admin, err := adminRepo.Get(ctx)
	if err == nil {
		return admin, false, nil
	}

	if _, notFound := stdErrors.AsType[*errors.NotFoundError](err); !notFound {
		return nil, false, err
	}

	hash, err := hashPassword(password)
	if err != nil {
		return nil, false, err
	}

	key, err := randomBytes(signingKeyBytes)
	if err != nil {
		return nil, false, err
	}

	admin = entity.NewAdmin(hash, password == "proipam", key)
	if err := adminRepo.Create(ctx, admin); err != nil {
		return nil, false, err
	}

	return admin, true, nil
}
