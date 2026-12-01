package gorm

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/luanmateuz/proipam/internal/adapter/repository/gorm/model"
	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	domainErrors "github.com/luanmateuz/proipam/pkg/errors"
)

// adminID is the id of the only administrator row.
const adminID = 1

type adminRepository struct {
	db *gorm.DB
}

func NewAdminRepository(db *gorm.DB) ports.AdminRepository {
	return &adminRepository{db: db}
}

func (r *adminRepository) Get(ctx context.Context) (*entity.Admin, error) {
	var gormModel model.Admin

	err := r.db.WithContext(ctx).Where("id = ?", adminID).First(&gormModel).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainErrors.NewNotFoundError(adminID, "admin")
		}

		return nil, domainErrors.NewInternalError("failed to find admin", err)
	}

	return adminModelToDomain(&gormModel), nil
}

func (r *adminRepository) Create(ctx context.Context, admin *entity.Admin) error {
	gormModel := domainToAdminModel(admin)

	if err := r.db.WithContext(ctx).Create(&gormModel).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return domainErrors.NewConflictError("admin", "the administrator already exists")
		}

		return domainErrors.NewInternalError("failed to create admin", err)
	}

	return nil
}

func (r *adminRepository) Save(ctx context.Context, admin *entity.Admin) error {
	gormModel := domainToAdminModel(admin)

	result := r.db.WithContext(ctx).Model(&model.Admin{}).Where("id = ?", adminID).Updates(map[string]any{
		"password_hash":        gormModel.PasswordHash,
		"default_password":     gormModel.DefaultPassword,
		"session_version":      gormModel.SessionVersion,
		"api_token_id":         gormModel.APITokenID,
		"api_token_created_at": gormModel.APITokenCreatedAt,
		"updated_at":           gormModel.UpdatedAt,
	})

	if result.Error != nil {
		return domainErrors.NewInternalError("failed to save admin", result.Error)
	}

	if result.RowsAffected == 0 {
		return domainErrors.NewNotFoundError(adminID, "admin")
	}

	return nil
}

func domainToAdminModel(admin *entity.Admin) *model.Admin {
	var apiTokenID *string
	if admin.APITokenID != "" {
		id := admin.APITokenID
		apiTokenID = &id
	}

	return &model.Admin{
		ID:                adminID,
		PasswordHash:      admin.PasswordHash,
		DefaultPassword:   admin.DefaultPassword,
		SessionVersion:    admin.SessionVersion,
		APITokenID:        apiTokenID,
		APITokenCreatedAt: admin.APITokenCreatedAt,
		SigningKey:        admin.SigningKey,
		CreatedAt:         admin.CreatedAt,
		UpdatedAt:         admin.UpdatedAt,
	}
}

func adminModelToDomain(gormModel *model.Admin) *entity.Admin {
	admin := &entity.Admin{
		PasswordHash:      gormModel.PasswordHash,
		DefaultPassword:   gormModel.DefaultPassword,
		SessionVersion:    gormModel.SessionVersion,
		APITokenCreatedAt: gormModel.APITokenCreatedAt,
		SigningKey:        gormModel.SigningKey,
		CreatedAt:         gormModel.CreatedAt,
		UpdatedAt:         gormModel.UpdatedAt,
	}

	if gormModel.APITokenID != nil {
		admin.APITokenID = *gormModel.APITokenID
	}

	return admin
}
