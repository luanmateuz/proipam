package gorm

import (
	"context"
	"encoding/json"
	"errors"

	"gorm.io/gorm"

	"github.com/luanmateuz/proipam/internal/adapter/repository/gorm/model"
	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	domainErrors "github.com/luanmateuz/proipam/pkg/errors"
)

type networkRepository struct {
	db *gorm.DB
}

func NewNetworkRepository(db *gorm.DB) ports.NetworkRepository {
	return &networkRepository{db: db}
}

func (r *networkRepository) Create(ctx context.Context, network *entity.Network) error {
	gormModel := domainToNetworkModel(network)

	if err := r.db.WithContext(ctx).Create(gormModel).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return domainErrors.NewConflictError("network", "a network block with this network and ciddr already exists for this organization")
		}

		if errors.Is(err, gorm.ErrForeignKeyViolated) {
			return domainErrors.NewNotFoundError(network.OrganizationID, "organization")
		}

		return domainErrors.NewInternalError("failed to create a network block", err)
	}

	network.ID = gormModel.ID

	return nil
}

func (r *networkRepository) FindByID(ctx context.Context, id int) (*entity.Network, error) {
	var gormModel model.Network

	err := r.db.WithContext(ctx).Where("id = ?", id).First(&gormModel).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainErrors.NewNotFoundError(id, "network")
		}

		return nil, domainErrors.NewInternalError("failed to find network", err)
	}

	return networkModelToDomain(&gormModel)
}

func (r *networkRepository) FindAll(ctx context.Context, limit, offset int) ([]*entity.Network, int64, error) {
	var gormModels []model.Network
	var total int64

	// Get total count
	if err := r.db.WithContext(ctx).Model(&model.Network{}).Count(&total).Error; err != nil {
		return nil, 0, domainErrors.NewInternalError("failed to count networks", err)
	}

	// Get paginated results
	err := r.db.WithContext(ctx).Limit(limit).Offset(offset).Find(&gormModels).Error
	if err != nil {
		return nil, 0, domainErrors.NewInternalError("failed to find networks", err)
	}

	networks := make([]*entity.Network, 0, len(gormModels))
	for _, gormModel := range gormModels {
		tempNetwork, err := networkModelToDomain(&gormModel)
		if err != nil {
			return nil, 0, err
		}
		networks = append(networks, tempNetwork)
	}

	return networks, total, nil
}

func (r *networkRepository) FindByOrganizationID(ctx context.Context, organizationID int) ([]*entity.Network, error) {
	var gormModels []model.Network

	err := r.db.WithContext(ctx).Where("organization_id = ?", organizationID).Find(&gormModels).Error
	if err != nil {
		return nil, domainErrors.NewInternalError("failed to find network blocks by organization", err)
	}

	networks := make([]*entity.Network, 0, len(gormModels))
	for _, gormModel := range gormModels {
		network, err := networkModelToDomain(&gormModel)
		if err != nil {
			return nil, err
		}

		networks = append(networks, network)
	}

	return networks, nil
}

func (r *networkRepository) Update(ctx context.Context, network *entity.Network) error {
	gormModel := domainToNetworkModel(network)

	result := r.db.WithContext(ctx).Model(&model.Network{}).Where("id = ?", network.ID).Updates(map[string]any{
		"description": gormModel.Description,
		"tags":        gormModel.Tags,
		"updated_at":  gormModel.UpdatedAt,
	})

	if result.Error != nil {
		return domainErrors.NewInternalError("failed to update network block", result.Error)
	}

	if result.RowsAffected == 0 {
		return domainErrors.NewNotFoundError(network.ID, "network")
	}

	return nil
}

func (r *networkRepository) Delete(ctx context.Context, id int) error {
	result := r.db.WithContext(ctx).Delete(&model.Network{}, "id = ?", id)
	if result.Error != nil {
		return domainErrors.NewInternalError("failed to delete network block", result.Error)
	}

	if result.RowsAffected == 0 {
		return domainErrors.NewNotFoundError(id, "network")
	}

	return nil
}

func (r *networkRepository) CountSubnets(ctx context.Context, blockID int) (int64, error) {
	var count int64

	err := r.db.WithContext(ctx).Model(&model.Subnet{}).Where("network_id = ?", blockID).Count(&count).Error
	if err != nil {
		return 0, domainErrors.NewInternalError("failed to count subnets", err)
	}

	return count, nil
}

func (r *networkRepository) ExistsByNetworkCIDR(ctx context.Context, organizationID int, network string, cidr int) (bool, error) {
	var count int64

	err := r.db.WithContext(ctx).Model(&model.Network{}).Where("organization_id = ? AND network = ? AND cidr = ?", organizationID, network, cidr).Count(&count).Error
	if err != nil {
		return false, domainErrors.NewInternalError("failed to check network block existence by network/cidr", err)
	}

	return count > 0, nil
}

// domainToNetworkModel converts a domain to a GORM model.
func domainToNetworkModel(network *entity.Network) *model.Network {
	tags := "[]"
	if len(network.Tags) > 0 {
		if data, err := json.Marshal(network.Tags); err == nil {
			tags = string(data)
		}
	}

	return &model.Network{
		ID:             network.ID,
		OrganizationID: network.OrganizationID,
		Network:        network.Network,
		CIDR:           network.CIDR,
		Description:    network.Description,
		Tags:           tags,
		CreatedAt:      network.CreatedAt,
		UpdatedAt:      network.UpdatedAt,
	}
}

// networkModelToDomain converts a GORM model to a domain.
func networkModelToDomain(gormModel *model.Network) (*entity.Network, error) {
	// Parse tags from JSON string
	var tags []string
	if gormModel.Tags != "" && gormModel.Tags != "[]" {
		if err := json.Unmarshal([]byte(gormModel.Tags), &tags); err != nil {
			// If parsing fails, use empty slice
			tags = []string{}
		}
	} else {
		tags = []string{}
	}

	return &entity.Network{
		ID:             gormModel.ID,
		OrganizationID: gormModel.OrganizationID,
		Network:        gormModel.Network,
		CIDR:           gormModel.CIDR,
		Description:    gormModel.Description,
		Tags:           tags,
		CreatedAt:      gormModel.CreatedAt,
		UpdatedAt:      gormModel.UpdatedAt,
	}, nil
}
