package gorm

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/luanmateuz/proipam/internal/adapter/repository/gorm/model"
	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	domainErrors "github.com/luanmateuz/proipam/pkg/errors"
)

const upsertChunk = 200

type discoveryRepository struct {
	db *gorm.DB
}

func NewDiscoveryRepository(db *gorm.DB) ports.DiscoveryRepository {
	return &discoveryRepository{db: db}
}

func (r *discoveryRepository) InsertDiscovery(ctx context.Context, ips []*entity.IPDiscovery) error {
	if len(ips) == 0 {
		return nil
	}

	rows := make([]model.IPDiscovery, 0, len(ips))
	for _, ip := range ips {
		if !ip.Responded {
			continue
		}

		ipDiscovered := model.IPDiscovery{
			SubnetID:     ip.SubnetID,
			IPAddress:    ip.IPAddress,
			Responded:    ip.Responded,
			RTTNanos:     ip.RTT.Nanoseconds(),
			DiscoveredAt: ip.DiscoveredAt,
		}

		rows = append(rows, ipDiscovered)
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for start := 0; start < len(rows); start += upsertChunk {
			end := min(start+upsertChunk, len(rows))

			err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "subnet_id"}, {Name: "ip_address"}},
				DoUpdates: clause.AssignmentColumns([]string{"responded", "rtt_nanos", "discovered_at"}),
			}).Create(rows[start:end]).Error
			if err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return domainErrors.NewInternalError("failed to insert discovery", err)
	}

	return nil
}

func (r *discoveryRepository) FindBySubnetIDAndIPAddresses(ctx context.Context, subnetID int, ipAddresses []string) (map[string]*entity.IPDiscovery, error) {
	ips := make(map[string]*entity.IPDiscovery, len(ipAddresses))

	if len(ipAddresses) == 0 {
		return ips, nil
	}

	var rows []model.IPDiscovery

	err := r.db.WithContext(ctx).Where("subnet_id = ? AND ip_address IN ?", subnetID, ipAddresses).Find(&rows).Error
	if err != nil {
		return nil, domainErrors.NewInternalError("failed to find discovery", err)
	}

	for index := range rows {
		ips[rows[index].IPAddress] = ipDiscoveryModelToDomain(&rows[index])
	}

	return ips, nil
}

func (r *discoveryRepository) SubnetSummary(ctx context.Context, subnetID int) (ports.DiscoverySummary, error) {
	var counts struct {
		DiscoveredCount int
		RespondedCount  int
	}

	err := r.db.WithContext(ctx).Model(&model.IPDiscovery{}).Select("COUNT(*) AS discovered_count, COALESCE(SUM(CASE WHEN responded THEN 1 ELSE 0 END), 0) AS responded_count").Where("subnet_id = ?", subnetID).Scan(&counts).Error
	if err != nil {
		return ports.DiscoverySummary{}, domainErrors.NewInternalError("failed to summarize discovery", err)
	}

	summary := ports.DiscoverySummary{
		DiscoveredCount: counts.DiscoveredCount,
		RespondedCount:  counts.RespondedCount,
	}

	var latest model.IPDiscovery

	result := r.db.WithContext(ctx).Where("subnet_id = ?", subnetID).Order("discovered_at DESC").Limit(1).Find(&latest)
	if result.Error != nil {
		return ports.DiscoverySummary{}, domainErrors.NewInternalError("failed to find the most recent discovery", result.Error)
	}

	if result.RowsAffected > 0 {
		discoveredAt := latest.DiscoveredAt
		summary.LastDiscoveredAt = &discoveredAt
	}
	return summary, nil
}

func (r *discoveryRepository) DeleteBySubnetID(ctx context.Context, subnetID int) error {
	err := conn(ctx, r.db).Where("subnet_id = ?", subnetID).Delete(&model.IPDiscovery{}).Error
	if err != nil {
		return domainErrors.NewInternalError("failed to delete discovery", err)
	}

	return nil
}

func (r *discoveryRepository) DeleteBySubnetIDAndIPAddresses(ctx context.Context, subnetID int, ipAddresses []string) error {
	err := conn(ctx, r.db).Where("subnet_id = ? AND ip_address IN ?", subnetID, ipAddresses).Delete(&model.IPDiscovery{}).Error
	if err != nil {
		return domainErrors.NewInternalError("failed to delete old discovery results", err)
	}

	return nil
}

// CountUnmanagedBySubnet follows the rule of SubnetIPAddress.Unmanaged: the address
// responded and is not allocated.
func (r *discoveryRepository) CountUnmanagedBySubnet(ctx context.Context) (map[int]int, error) {
	var rows []struct {
		SubnetID int
		Total    int
	}

	err := r.db.WithContext(ctx).Table("discovery_ips AS d").
		Select("d.subnet_id AS subnet_id, COUNT(*) AS total").
		Joins("LEFT JOIN ips AS i ON i.subnet_id = d.subnet_id AND i.ip_address = d.ip_address").
		Where("d.responded = ? AND i.id IS NULL", true).
		Group("d.subnet_id").
		Scan(&rows).Error
	if err != nil {
		return nil, domainErrors.NewInternalError("failed to count unmanaged addresses", err)
	}

	counts := make(map[int]int, len(rows))
	for _, row := range rows {
		counts[row.SubnetID] = row.Total
	}

	return counts, nil
}

func ipDiscoveryModelToDomain(row *model.IPDiscovery) *entity.IPDiscovery {
	return &entity.IPDiscovery{
		ID:           row.ID,
		SubnetID:     row.SubnetID,
		IPAddress:    row.IPAddress,
		Responded:    row.Responded,
		RTT:          time.Duration(row.RTTNanos),
		DiscoveredAt: row.DiscoveredAt,
	}
}
