package discovery

import (
	"context"
	"log/slog"
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/usecase/audit"
)

// startSnapshot is the "after" of the discovery_start event.
type startSnapshot struct {
	Subnet         string     `json:"subnet"`
	Status         ScanStatus `json:"status"`
	TotalAddresses int        `json:"totalAddresses"`
}

// finishSnapshot is the "after" of the discovery_finish event.
type finishSnapshot struct {
	Subnet         string     `json:"subnet"`
	Status         ScanStatus `json:"status"`
	TotalAddresses int        `json:"totalAddresses"`
	RespondedCount int        `json:"respondedCount"`
	RespondedIPs   []string   `json:"respondedIPs"`
	DurationMs     int64      `json:"durationMs"`
	Error          string     `json:"error,omitempty"`
}

func (uc *StartSubnetDiscoveryUseCase) recordStart(ctx context.Context, subnet *entity.Subnet, totalAddresses int) error {
	event, err := audit.New(entity.AuditDiscoveryStart, entity.AuditSubnet, subnet.ID, nil, startSnapshot{
		Subnet:         subnet.GetCIDRNotation(),
		Status:         ScanRunning,
		TotalAddresses: totalAddresses,
	})
	if err != nil {
		return err
	}

	return uc.audit.Record(ctx, event)
}

func (uc *StartSubnetDiscoveryUseCase) recordFinish(ctx context.Context, logger *slog.Logger, subnet *entity.Subnet, totalAddresses int, respondedIPs []string, duration time.Duration, sweepErr error) {
	snapshot := finishSnapshot{
		Subnet:         subnet.GetCIDRNotation(),
		Status:         ScanCompleted,
		TotalAddresses: totalAddresses,
		RespondedCount: len(respondedIPs),
		RespondedIPs:   respondedIPs,
		DurationMs:     duration.Milliseconds(),
	}

	if sweepErr != nil {
		snapshot.Status = ScanFailed
		snapshot.Error = sweepErr.Error()
	}

	event, err := audit.New(entity.AuditDiscoveryFinish, entity.AuditSubnet, subnet.ID, nil, snapshot)
	if err == nil {
		err = uc.audit.Record(ctx, event)
	}

	if err != nil {
		logger.LogAttrs(ctx, slog.LevelError, "failed to record the discovery_finish audit event",
			slog.String("error", err.Error()),
		)
	}
}
