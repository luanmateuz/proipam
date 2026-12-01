package auth

import (
	"context"
	"time"

	"github.com/luanmateuz/proipam/internal/ports"
)

type GetAdminOutput struct {
	Username          string
	DefaultPassword   bool
	APITokenCreatedAt *time.Time
}

type GetAdminUseCase struct {
	adminRepo ports.AdminRepository
	username  string
}

func NewGetAdminUseCase(adminRepo ports.AdminRepository, username string) *GetAdminUseCase {
	return &GetAdminUseCase{
		adminRepo: adminRepo,
		username:  username,
	}
}

func (uc *GetAdminUseCase) Execute(ctx context.Context) (*GetAdminOutput, error) {
	admin, err := uc.adminRepo.Get(ctx)
	if err != nil {
		return nil, err
	}

	return &GetAdminOutput{
		Username:          uc.username,
		DefaultPassword:   admin.DefaultPassword,
		APITokenCreatedAt: admin.APITokenCreatedAt,
	}, nil
}
