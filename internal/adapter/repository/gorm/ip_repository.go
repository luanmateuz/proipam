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

type ipRepository struct {
	db *gorm.DB
}

func NewIPRepository(db *gorm.DB) ports.IPRepository {
	return &ipRepository{db: db}
}

func (r *ipRepository) Create(ctx context.Context, ip *entity.IP) error {
	gormModel := domainToIPModel(ip)

	if err := r.db.WithContext(ctx).Create(gormModel).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return domainErrors.NewConflictError("ip", "ip address is already allocated in this subnet")
		}

		if errors.Is(err, gorm.ErrForeignKeyViolated) {
			return domainErrors.NewNotFoundError(ip.SubnetID, "subnet")
		}

		return domainErrors.NewInternalError("failed to created IP allocation", err)
	}

	ip.ID = gormModel.ID

	return nil
}

func (r *ipRepository) Update(ctx context.Context, ip *entity.IP) error {
	gormModel := domainToIPModel(ip)

	updates := map[string]any{
		"ip_address":  gormModel.IPAddress,
		"mac_address": gormModel.MACAddress,
		"status":      gormModel.Status,
		"hostname":    gormModel.Hostname,
		"note":        gormModel.Note,
		"updated_at":  gormModel.UpdatedAt,
	}

	result := r.db.WithContext(ctx).Model(&model.IP{}).Where("id = ?", ip.ID).Updates(updates)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
			return domainErrors.NewConflictError("ip", "ip address is already allocated in this subnet")
		}

		return domainErrors.NewInternalError("failed to update IP allocation", result.Error)
	}

	if result.RowsAffected == 0 {
		return domainErrors.NewNotFoundError(ip.ID, "ip_allocation")
	}

	return nil
}

func (r *ipRepository) Delete(ctx context.Context, id int) error {
	result := r.db.WithContext(ctx).Delete(&model.IP{}, "id = ?", id)
	if result.Error != nil {
		return domainErrors.NewInternalError("failed to delete ip allocation", result.Error)
	}

	if result.RowsAffected == 0 {
		return domainErrors.NewNotFoundError(id, "ip")
	}

	return nil
}

func (r *ipRepository) FindByID(ctx context.Context, id int) (*entity.IP, error) {
	var gormModel model.IP

	err := r.db.WithContext(ctx).Where("id = ?", id).First(&gormModel).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainErrors.NewNotFoundError(id, "ip")
		}

		return nil, domainErrors.NewInternalError("failed to find IP allocation", err)
	}

	return ipModelToDomain(&gormModel), nil
}

func (r *ipRepository) FindBySubnetID(ctx context.Context, subnetID, limit, offset int) ([]*entity.IP, int64, error) {
	var gormModels []model.IP
	var total int64

	err := r.db.WithContext(ctx).Model(&model.IP{}).Where("subnet_id = ?", subnetID).Count(&total).Error
	if err != nil {
		return nil, 0, domainErrors.NewInternalError("failed to count ip allocations for subnet", err)
	}

	err = r.db.WithContext(ctx).
		Where("subnet_id = ?", subnetID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&gormModels).Error
	if err != nil {
		return nil, 0, domainErrors.NewInternalError("failed to find ip allocations", err)
	}

	allocations := make([]*entity.IP, 0, len(gormModels))
	for _, dbModel := range gormModels {
		allocations = append(allocations, ipModelToDomain(&dbModel))
	}

	return allocations, total, nil
}

func (r *ipRepository) FindBySubnetIDAndIPAddresses(ctx context.Context, subnetID int, ipAddresses []string) ([]*entity.IP, error) {
	if len(ipAddresses) == 0 {
		return []*entity.IP{}, nil
	}

	var gormModels []model.IP

	err := r.db.WithContext(ctx).Where("subnet_id = ? AND ip_address IN ?", subnetID, ipAddresses).Find(&gormModels).Error
	if err != nil {
		return nil, domainErrors.NewInternalError("failed to find ip allocations by address", err)
	}

	allocations := make([]*entity.IP, 0, len(gormModels))
	for _, dbModel := range gormModels {
		allocations = append(allocations, ipModelToDomain(&dbModel))
	}

	return allocations, nil
}

func (r *ipRepository) FindAll(ctx context.Context, limit, offset int) ([]*entity.IP, int64, error) {
	var gormModels []model.IP
	var total int64

	err := r.db.WithContext(ctx).Model(&model.IP{}).Count(&total).Error
	if err != nil {
		return nil, 0, domainErrors.NewInternalError("failed to count ip allocations", err)
	}

	err = r.db.WithContext(ctx).Order("created_at DESC").Limit(limit).Offset(offset).Find(&gormModels).Error
	if err != nil {
		return nil, 0, domainErrors.NewInternalError("failed to find ip allocations", err)
	}

	allocations := make([]*entity.IP, 0, len(gormModels))
	for _, dbModel := range gormModels {
		allocations = append(allocations, ipModelToDomain(&dbModel))
	}

	return allocations, total, nil
}

func (r *ipRepository) ExistsInSubnet(ctx context.Context, subnetID int, ipAddress string) (bool, error) {
	var count int64

	err := r.db.WithContext(ctx).Model(&model.IP{}).Where("subnet_id = ? AND ip_address = ?", subnetID, ipAddress).Count(&count).Error
	if err != nil {
		return false, domainErrors.NewInternalError("failed to check IP existence in subnet", err)
	}

	return count > 0, nil
}

func (r *ipRepository) CountByNetworkBlockID(ctx context.Context, networkID int) (int64, error) {
	var count int64

	err := r.db.WithContext(ctx).Model(&entity.IP{}).Joins("JOIN subnets ON subnets.id = ips.subnet_id").Where("subnets.network_id = ?", networkID).Count(&count).Error
	if err != nil {
		return 0, domainErrors.NewInternalError("failed to count ip allocations by network block", err)
	}

	return count, nil
}

func (r *ipRepository) CountByStatusForSubnetIDs(ctx context.Context, subnetIDs []int) (map[int]ports.IPAllocationCounts, error) {
	counts := make(map[int]ports.IPAllocationCounts, len(subnetIDs))

	if len(subnetIDs) == 0 {
		return counts, nil
	}

	var rows []struct {
		SubnetID int
		Status   string
		Total    int
	}

	err := r.db.WithContext(ctx).Model(&model.IP{}).Select("subnet_id, status, COUNT(*) AS total").Where("subnet_id IN ?", subnetIDs).Group("subnet_id, status").Scan(&rows).Error
	if err != nil {
		return nil, domainErrors.NewInternalError("failed to count ip allocations by status", err)
	}

	for _, row := range rows {
		entry := counts[row.SubnetID]

		switch model.AllocationStatus(row.Status) {
		case model.StatusAssigned:
			entry.Assigned = row.Total
		case model.StatusReserved:
			entry.Reserved = row.Total
		}

		counts[row.SubnetID] = entry
	}

	return counts, nil
}

func domainToIPModel(ip *entity.IP) *model.IP {
	return &model.IP{
		ID:         ip.ID,
		SubnetID:   ip.SubnetID,
		IPAddress:  ip.IPAddress,
		MACAddress: ip.MACAddress,
		Status:     model.AllocationStatus(ip.Status),
		Hostname:   ip.Hostname,
		Note:       ip.Note,
		CreatedAt:  ip.CreatedAt,
		UpdatedAt:  ip.UpdatedAt,
	}
}

func ipModelToDomain(gormModel *model.IP) *entity.IP {
	return &entity.IP{
		ID:         gormModel.ID,
		SubnetID:   gormModel.SubnetID,
		IPAddress:  gormModel.IPAddress,
		MACAddress: gormModel.MACAddress,
		Status:     entity.AllocationStatus(gormModel.Status),
		Hostname:   gormModel.Hostname,
		Note:       gormModel.Note,
		CreatedAt:  gormModel.CreatedAt,
		UpdatedAt:  gormModel.UpdatedAt,
	}
}
