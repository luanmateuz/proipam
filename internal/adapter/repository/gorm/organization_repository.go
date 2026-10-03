package gorm

import (
	"context"
	"errors"

	"github.com/luanmateuz/proipam/internal/adapter/repository/gorm/model"
	"github.com/luanmateuz/proipam/internal/domain"
	"github.com/luanmateuz/proipam/internal/ports"
	"gorm.io/gorm"
)

type organizationRepository struct {
	db *gorm.DB
}

func NewOrganizationRepository(db *gorm.DB) ports.OrganizationRepository {
	return &organizationRepository{db: db}
}

func (r *organizationRepository) Create(ctx context.Context, org *domain.Organization) error {
	gormModel := domainToOrganizationModel(org)

	if err := r.db.WithContext(ctx).Create(gormModel).Error; err != nil {
		return errors.New("failed to create organization")
	}

	// Update ID
	org.ID = gormModel.ID

	return nil
}

// domainToOrganizationModel converts a domain to a GORM model
func domainToOrganizationModel(org *domain.Organization) *model.Organization {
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

// organizationModelToDomain converts a GORM model to a domain
func organizationModelToDomain(gormModel *model.Organization) *domain.Organization {
	return &domain.Organization{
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
