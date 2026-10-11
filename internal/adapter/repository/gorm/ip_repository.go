package gorm

import (
	"context"
	"errors"

	"github.com/luanmateuz/proipam/internal/adapter/repository/gorm/model"
	"github.com/luanmateuz/proipam/internal/domain"
	"github.com/luanmateuz/proipam/internal/ports"
	domainErrors "github.com/luanmateuz/proipam/pkg/errors"
	"gorm.io/gorm"
)

type ipRepository struct {
	db *gorm.DB
}

func NewIPRepository(db *gorm.DB) ports.IPRepository {
	return &ipRepository{db: db}
}

func (r *ipRepository) Create(ctx context.Context, ip *domain.IP) error {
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

func domainToIPModel(ip *domain.IP) *model.IP {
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
