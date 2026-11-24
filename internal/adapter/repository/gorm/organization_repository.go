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

type organizationRepository struct {
	db *gorm.DB
}

func NewOrganizationRepository(db *gorm.DB) ports.OrganizationRepository {
	return &organizationRepository{db: db}
}

func (r *organizationRepository) Create(ctx context.Context, org *entity.Organization) error {
	gormModel := domainToOrganizationModel(org)

	if err := r.db.WithContext(ctx).Create(gormModel).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return domainErrors.NewConflictError("organization", "organization with this code already exists")
		}

		return domainErrors.NewInternalError("failed to create organization", err)
	}

	// Update ID
	org.ID = gormModel.ID

	return nil
}

func (r *organizationRepository) FindByID(ctx context.Context, id int) (*entity.Organization, error) {
	var gormModel model.Organization

	err := r.db.WithContext(ctx).Where("id = ?", id).First(&gormModel).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainErrors.NewNotFoundError(id, "organization")
		}

		return nil, domainErrors.NewInternalError("failed to find organization", err)
	}

	return organizationModelToDomain(&gormModel), nil
}

func (r *organizationRepository) FindAll(ctx context.Context, limit, offset int) ([]*entity.Organization, int64, error) {
	var gormModels []model.Organization
	var total int64

	if err := r.db.WithContext(ctx).Model(&model.Organization{}).Count(&total).Error; err != nil {
		return nil, 0, domainErrors.NewInternalError("failed to count organizations", err)
	}

	err := r.db.WithContext(ctx).Limit(limit).Offset(offset).Find(&gormModels).Error
	if err != nil {
		return nil, 0, domainErrors.NewInternalError("failed to find organizations", err)
	}

	organizations := make([]*entity.Organization, 0, len(gormModels))
	for _, gormModel := range gormModels {
		organizations = append(organizations, organizationModelToDomain(&gormModel))
	}

	return organizations, total, nil
}

func (r *organizationRepository) FindAllActive(ctx context.Context, limit, offset int) ([]*entity.Organization, int64, error) {
	var gormModels []model.Organization
	var total int64

	if err := r.db.WithContext(ctx).Model(&model.Organization{}).Where("active = ?", true).Count(&total).Error; err != nil {
		return nil, 0, domainErrors.NewInternalError("failed to count active organizations", err)
	}

	err := r.db.WithContext(ctx).Limit(limit).Offset(offset).Where("active = ?", true).Find(&gormModels).Error
	if err != nil {
		return nil, 0, domainErrors.NewInternalError("failed to find active organizations", err)
	}

	organizations := make([]*entity.Organization, 0, len(gormModels))
	for _, gormModel := range gormModels {
		organizations = append(organizations, organizationModelToDomain(&gormModel))
	}

	return organizations, total, nil
}

func (r *organizationRepository) Update(ctx context.Context, org *entity.Organization) error {
	gormModel := domainToOrganizationModel(org)

	updates := map[string]any{
		"name":        gormModel.Name,
		"code":        gormModel.Code,
		"description": gormModel.Description,
		"contact":     gormModel.Contact,
		"active":      gormModel.Active,
		"updated_at":  gormModel.UpdatedAt,
	}

	result := r.db.WithContext(ctx).Model(&model.Organization{}).Where("id = ?", org.ID).Updates(updates)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
			return domainErrors.NewConflictError("organization", "organization with this code already exists")
		}

		return domainErrors.NewInternalError("failed to update organization", result.Error)
	}

	if result.RowsAffected == 0 {
		return domainErrors.NewNotFoundError(org.ID, "organization")
	}

	return nil
}

func (r *organizationRepository) Delete(ctx context.Context, id int) error {
	result := r.db.WithContext(ctx).Delete(&model.Organization{}, "id = ?", id)

	if result.Error != nil {
		return domainErrors.NewInternalError("failed to delete organization", result.Error)
	}

	if result.RowsAffected == 0 {
		return domainErrors.NewNotFoundError(id, "organization")
	}

	return nil
}

func (r *organizationRepository) Exists(ctx context.Context, id int) (bool, error) {
	var exists int64

	err := r.db.WithContext(ctx).Model(&model.Organization{}).Where("id = ?", id).Count(&exists).Error
	if err != nil {
		return false, domainErrors.NewInternalError("failed to check organization existence", err)
	}

	return exists > 0, nil
}

func (r *organizationRepository) ExistsByCode(ctx context.Context, code string, excludeID int) (bool, error) {
	var exists int64

	query := r.db.WithContext(ctx).Model(&model.Organization{}).Where("code = ?", code)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}

	err := query.Count(&exists).Error
	if err != nil {
		return false, domainErrors.NewInternalError("failed to check organization code existence", err)
	}

	return exists > 0, nil
}

func (r *organizationRepository) CountNetworkBlocks(ctx context.Context, id int) (int64, error) {
	var count int64

	err := r.db.WithContext(ctx).Model(&model.Network{}).Where("organization_id = ?", id).Count(&count).Error
	if err != nil {
		return 0, domainErrors.NewInternalError("failed to count network blocks", err)
	}

	return count, nil
}

// domainToOrganizationModel converts a domain to a GORM model.
func domainToOrganizationModel(org *entity.Organization) *model.Organization {
	return &model.Organization{
		ID:          org.ID,
		Name:        org.Name,
		Code:        org.Code,
		Description: org.Description,
		Contact:     org.Contact,
		Active:      org.Active,
		CreatedAt:   org.CreatedAt,
		UpdatedAt:   org.UpdatedAt,
	}
}

// organizationModelToDomain converts a GORM model to a domain.
func organizationModelToDomain(gormModel *model.Organization) *entity.Organization {
	return &entity.Organization{
		ID:          gormModel.ID,
		Name:        gormModel.Name,
		Code:        gormModel.Code,
		Description: gormModel.Description,
		Contact:     gormModel.Contact,
		Active:      gormModel.Active,
		CreatedAt:   gormModel.CreatedAt,
		UpdatedAt:   gormModel.UpdatedAt,
	}
}
