package gorm

import (
	"context"
	"log"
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

func (r *discoveryRepository) SaveProbes(ctx context.Context, probes []*entity.AddressProbe) error {
	if len(probes) == 0 {
		return nil
	}

	rows := make([]model.AddressProbe, 0, len(probes))
	for _, probe := range probes {
		if !probe.Responded {
			continue
		}

		ipProbed := model.AddressProbe{
			SubnetID:  probe.SubnetID,
			IPAddress: probe.IPAddress,
			Responded: probe.Responded,
			RTTNanos:  probe.RTT.Nanoseconds(),
			ProbedAt:  probe.ProbedAt,
		}
		log.Printf("discovered IP: subnetID: %d, IP Addr: %s, Responded: %t", ipProbed.SubnetID, ipProbed.IPAddress, ipProbed.Responded)

		rows = append(rows, ipProbed)
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for start := 0; start < len(rows); start += upsertChunk {
			end := min(start+upsertChunk, len(rows))

			err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "subnet_id"}, {Name: "ip_address"}},
				DoUpdates: clause.AssignmentColumns([]string{"responded", "rtt_nanos", "probed_at"}),
			}).Create(rows[start:end]).Error
			if err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return domainErrors.NewInternalError("failed to save discovery probes", err)
	}

	return nil
}

func (r *discoveryRepository) FindBySubnetIDAndIPAddresses(ctx context.Context, subnetID int, ipAddresses []string) (map[string]*entity.AddressProbe, error) {
	probes := make(map[string]*entity.AddressProbe, len(ipAddresses))

	if len(ipAddresses) == 0 {
		return probes, nil
	}

	var rows []model.AddressProbe

	err := r.db.WithContext(ctx).Where("subnet_id = ? AND ip_address IN ?", subnetID, ipAddresses).Find(&rows).Error
	if err != nil {
		return nil, domainErrors.NewInternalError("failed to find discovery probes", err)
	}

	for index := range rows {
		probes[rows[index].IPAddress] = probeModelToDomain(&rows[index])
	}

	return probes, nil
}

func (r *discoveryRepository) SubnetSummary(ctx context.Context, subnetID int) (ports.DiscoverySummary, error) {
	var counts struct {
		ProbedCount    int
		RespondedCount int
	}

	err := r.db.WithContext(ctx).Model(&model.AddressProbe{}).Select("COUNT(*) AS probed_count, COALESCE(SUM(CASE WHEN responded THEN 1 ELSE 0 END), 0) AS responded_count").Where("subnet_id = ?", subnetID).Scan(&counts).Error
	if err != nil {
		return ports.DiscoverySummary{}, domainErrors.NewInternalError("failed to summarize discovery probes", err)
	}

	summary := ports.DiscoverySummary{
		ProbedCount:    counts.ProbedCount,
		RespondedCount: counts.RespondedCount,
	}

	var latest model.AddressProbe

	result := r.db.WithContext(ctx).Where("subnet_id = ?", subnetID).Order("probed_at DESC").Limit(1).Find(&latest)
	if result.Error != nil {
		return ports.DiscoverySummary{}, domainErrors.NewInternalError("failed to find the most recent discovery probe", result.Error)
	}

	if result.RowsAffected > 0 {
		probedAt := latest.ProbedAt
		summary.LastProbedAt = &probedAt
	}
	return summary, nil
}

func (r *discoveryRepository) DeleteBySubnetID(ctx context.Context, subnetID int) error {
	err := r.db.WithContext(ctx).Where("subnet_id = ?", subnetID).Delete(&model.AddressProbe{}).Error
	if err != nil {
		return domainErrors.NewInternalError("failed to delete discovery probes", err)
	}

	return nil
}

func probeModelToDomain(row *model.AddressProbe) *entity.AddressProbe {
	return &entity.AddressProbe{
		ID:        row.ID,
		SubnetID:  row.SubnetID,
		IPAddress: row.IPAddress,
		Responded: row.Responded,
		RTT:       time.Duration(row.RTTNanos),
		ProbedAt:  row.ProbedAt,
	}
}
