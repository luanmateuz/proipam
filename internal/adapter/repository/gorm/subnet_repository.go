package gorm

import (
	"context"
	"errors"

	"github.com/luanmateuz/proipam/internal/adapter/repository/gorm/model"
	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	domainErrors "github.com/luanmateuz/proipam/pkg/errors"
	"gorm.io/gorm"
)

type subnetRepository struct {
	db *gorm.DB
}

func NewSubnetRepository(db *gorm.DB) ports.SubnetRepository {
	return &subnetRepository{db: db}
}

func (r *subnetRepository) Create(ctx context.Context, subnet *entity.Subnet) error {
	gormModel := domainToSubnetModel(subnet)

	if err := r.db.WithContext(ctx).Create(gormModel).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return domainErrors.NewConflictError("subnet", "subnet with this network and cidr already exists in network block")
		}

		if errors.Is(err, gorm.ErrForeignKeyViolated) {
			return domainErrors.NewNotFoundError(subnet.NetworkID, "network") // network block
		}

		return domainErrors.NewInternalError("failed to create subnet", err)
	}

	subnet.ID = gormModel.ID

	return nil
}

func (r *subnetRepository) FindByID(ctx context.Context, id int) (*entity.Subnet, error) {
	var gormModel model.Subnet

	err := r.db.WithContext(ctx).Where("id = ?", id).First(&gormModel).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainErrors.NewNotFoundError(id, "subnet")
		}

		return nil, domainErrors.NewInternalError("failed to find subnet", err)
	}

	return subnetModelToDomain(&gormModel), nil
}

func (r *subnetRepository) FindByNetworkIDWithPagination(ctx context.Context, networkID int, limit, offset int) ([]*entity.Subnet, int64, error) {
	var gormModels []model.Subnet
	var totalCount int64

	if err := r.db.WithContext(ctx).Model(&model.Subnet{}).Where("network_id = ?", networkID).Count(&totalCount).Error; err != nil {
		return nil, 0, domainErrors.NewInternalError("failed to count subnets by network id", err)
	}

	err := r.db.WithContext(ctx).
		Where("network_id = ?", networkID).
		Limit(limit).
		Offset(offset).
		Order("id DESC").
		Find(&gormModels).Error
	if err != nil {
		return nil, 0, domainErrors.NewInternalError("failed to find subnets by network id with pagination", err)
	}

	subnets := make([]*entity.Subnet, 0, len(gormModels))
	for _, gormModel := range gormModels {
		subnet := subnetModelToDomain(&gormModel)
		subnets = append(subnets, subnet)
	}

	return subnets, totalCount, nil
}

func (r *subnetRepository) FindAllWithPagination(ctx context.Context, limit, offset int) ([]*entity.Subnet, int64, error) {
	var gormModels []model.Subnet
	var totalCount int64

	if err := r.db.WithContext(ctx).Model(&model.Subnet{}).Count(&totalCount).Error; err != nil {
		return nil, 0, domainErrors.NewInternalError("failed to count subnets", err)
	}

	err := r.db.WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Order("id DESC").
		Find(&gormModels).Error
	if err != nil {
		return nil, 0, domainErrors.NewInternalError("failed to find subnets with pagination", err)
	}

	subnets := make([]*entity.Subnet, 0, len(gormModels))
	for _, gormModel := range gormModels {
		subnet := subnetModelToDomain(&gormModel)
		subnets = append(subnets, subnet)
	}

	return subnets, totalCount, nil
}

func (r *subnetRepository) FindAll(ctx context.Context) ([]*entity.Subnet, error) {
	var gormModels []model.Subnet

	err := r.db.WithContext(ctx).Find(&gormModels).Error
	if err != nil {
		return nil, domainErrors.NewInternalError("failed to find subnets", err)
	}

	subnets := make([]*entity.Subnet, 0, len(gormModels))
	for _, gormModel := range gormModels {
		subnet := subnetModelToDomain(&gormModel)

		subnets = append(subnets, subnet)
	}

	return subnets, nil
}

func (r *subnetRepository) Update(ctx context.Context, subnet *entity.Subnet) error {
	gormModel := domainToSubnetModel(subnet)

	updates := map[string]any{
		"name":        gormModel.Name,
		"description": gormModel.Description,
		"vlan_id":     gormModel.VlanID,
		"updated_at":  gormModel.UpdatedAt,
	}

	result := r.db.WithContext(ctx).Model(&model.Subnet{}).Where("id = ?", subnet.ID).Updates(updates)

	if result.Error != nil {
		return domainErrors.NewInternalError("failed to update subnet", result.Error)
	}

	if result.RowsAffected == 0 {
		return domainErrors.NewNotFoundError(subnet.ID, "subnet")
	}

	return nil
}

func (r *subnetRepository) Delete(ctx context.Context, id int) error {
	result := r.db.WithContext(ctx).Delete(&model.Subnet{}, "id = ?", id)
	if result.Error != nil {
		return domainErrors.NewInternalError("failed to delete subnet", result.Error)
	}

	if result.RowsAffected == 0 {
		return domainErrors.NewNotFoundError(id, "subnet")
	}

	return nil
}

func (r *subnetRepository) ExistsByNetworkCIDR(ctx context.Context, networkID int, network string, cidr int) (bool, error) {
	var count int64

	if err := r.db.WithContext(ctx).Model(&model.Subnet{}).Where("network_id = ?  AND network = ? AND cidr = ?", networkID, network, cidr).Count(&count).Error; err != nil {
		return false, domainErrors.NewInternalError("failed to check subnet existence by network/cidr", err)
	}

	return count > 0, nil
}

func (r *subnetRepository) FindByNetworkBlockID(ctx context.Context, networkID int) ([]*entity.Subnet, error) {
	var gormModels []model.Subnet

	err := r.db.WithContext(ctx).Where("network_id = ?", networkID).Order("created_at DESC").Find(&gormModels).Error
	if err != nil {
		return nil, domainErrors.NewInternalError("failed to find subnets by network block", err)
	}

	subnets := make([]*entity.Subnet, 0, len(gormModels))
	for _, gormModel := range gormModels {
		subnets = append(subnets, subnetModelToDomain(&gormModel))
	}

	return subnets, nil
}

// domainToSubnetModel converts a subnet to a GORM model
func domainToSubnetModel(subnet *entity.Subnet) *model.Subnet {
	return &model.Subnet{
		ID:          subnet.ID,
		NetworkID:   subnet.NetworkID,
		Network:     subnet.Network,
		CIDR:        subnet.CIDR,
		VlanID:      subnet.VlanID,
		Name:        subnet.Name,
		Description: subnet.Description,
		CreatedAt:   subnet.CreatedAt,
		UpdatedAt:   subnet.UpdatedAt,
	}
}

func subnetModelToDomain(gormModel *model.Subnet) *entity.Subnet {
	return &entity.Subnet{
		ID:          gormModel.ID,
		NetworkID:   gormModel.NetworkID,
		Name:        gormModel.Name,
		Network:     gormModel.Network,
		CIDR:        gormModel.CIDR,
		VlanID:      gormModel.VlanID,
		Description: gormModel.Description,
		CreatedAt:   gormModel.CreatedAt,
		UpdatedAt:   gormModel.UpdatedAt,
	}
}
