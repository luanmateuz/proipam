package dashboard

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/pkg/iputil"
)

const (
	// TopSubnetsLimit is how many subnets the utilization chart shows.
	TopSubnetsLimit = 10

	// NearFullUtilization is the alert threshold of the interface (useUtilization).
	NearFullUtilization = 75.0

	// StaleSweepAge is how old the last sweep of a subnet may be before it is listed.
	StaleSweepAge = 7 * 24 * time.Hour

	// ActivityDays is how many days the activity chart covers, today included.
	ActivityDays = 30

	// RecentEventsLimit is how many audit events the activity list shows.
	RecentEventsLimit = 10
)

type Totals struct {
	Organizations int
	Networks      int
	Subnets       int
	Allocations   int
	UsableIPs     int
	AssignedIPs   int
	ReservedIPs   int
	AvailableIPs  int
	Utilization   float64
}

// SubnetUsage is the occupation of a subnet, computed like GET /subnets/:id does.
type SubnetUsage struct {
	Subnet       *entity.Subnet
	UsableIPs    int
	AllocatedIPs int
	AvailableIPs int
	Utilization  float64
}

type Capacity struct {
	// TopSubnets are the most used subnets, the most used first.
	TopSubnets []SubnetUsage
	// NearFull are all the subnets at or above NearFullUtilization, the most used first.
	NearFull []SubnetUsage
}

type UnmanagedSubnet struct {
	Subnet    *entity.Subnet
	Unmanaged int
}

type StaleSubnet struct {
	Subnet *entity.Subnet
	// LastSweepAt is nil when the subnet was never swept.
	LastSweepAt *time.Time
}

type Discovery struct {
	Enabled          bool
	Unmanaged        int
	UnmanagedSubnets []UnmanagedSubnet
	// StaleSubnets is empty when discovery is disabled.
	StaleSubnets []StaleSubnet
}

type DayCount struct {
	// Day is the midnight of the day, in the time zone of the server.
	Day   time.Time
	Count int
}

type Activity struct {
	Recent []*entity.AuditEvent
	// PerDay has ActivityDays items, the oldest first, with zero on days without events.
	PerDay []DayCount
}

type Output struct {
	Totals    Totals
	Capacity  Capacity
	Discovery Discovery
	Activity  Activity
}

type GetDashboardUseCase struct {
	organizationRepo ports.OrganizationRepository
	networkRepo      ports.NetworkRepository
	subnetRepo       ports.SubnetRepository
	ipRepo           ports.IPRepository
	discoveryRepo    ports.DiscoveryRepository
	auditRepo        ports.AuditRepository
	calculator       *service.IPCalculator
	discoveryEnabled bool

	// now is replaced in the tests. Its location is the time zone of the activity days.
	now func() time.Time
}

func NewGetDashboardUseCase(organizationRepo ports.OrganizationRepository, networkRepo ports.NetworkRepository, subnetRepo ports.SubnetRepository, ipRepo ports.IPRepository, discoveryRepo ports.DiscoveryRepository, auditRepo ports.AuditRepository, calculator *service.IPCalculator, discoveryEnabled bool) *GetDashboardUseCase {
	return &GetDashboardUseCase{
		organizationRepo: organizationRepo,
		networkRepo:      networkRepo,
		subnetRepo:       subnetRepo,
		ipRepo:           ipRepo,
		discoveryRepo:    discoveryRepo,
		auditRepo:        auditRepo,
		calculator:       calculator,
		discoveryEnabled: discoveryEnabled,
		now:              time.Now,
	}
}

func (uc *GetDashboardUseCase) Execute(ctx context.Context) (*Output, error) {
	now := uc.now()

	_, organizations, err := uc.organizationRepo.FindAll(ctx, 1, 0)
	if err != nil {
		return nil, err
	}

	_, networks, err := uc.networkRepo.FindAll(ctx, 1, 0)
	if err != nil {
		return nil, err
	}

	subnets, err := uc.subnetRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	usages, totals, err := uc.subnetUsages(ctx, subnets)
	if err != nil {
		return nil, err
	}

	totals.Organizations = int(organizations)
	totals.Networks = int(networks)

	discovery, err := uc.discovery(ctx, subnets, now)
	if err != nil {
		return nil, err
	}

	activity, err := uc.activity(ctx, now)
	if err != nil {
		return nil, err
	}

	return &Output{
		Totals:    totals,
		Capacity:  capacity(usages),
		Discovery: discovery,
		Activity:  activity,
	}, nil
}

// subnetUsages counts the allocations of every subnet in one query, like the subnet list
// does for a page, and adds them up.
func (uc *GetDashboardUseCase) subnetUsages(ctx context.Context, subnets []*entity.Subnet) ([]SubnetUsage, Totals, error) {
	subnetIDs := make([]int, 0, len(subnets))
	for _, subnet := range subnets {
		subnetIDs = append(subnetIDs, subnet.ID)
	}

	counts, err := uc.ipRepo.CountByStatusForSubnetIDs(ctx, subnetIDs)
	if err != nil {
		return nil, Totals{}, err
	}

	totals := Totals{Subnets: len(subnets)}
	usages := make([]SubnetUsage, 0, len(subnets))

	for _, subnet := range subnets {
		allocations := counts[subnet.ID]
		stats := uc.calculator.GetSubnetStatistics(subnet, allocations.Assigned, allocations.Reserved)

		usages = append(usages, SubnetUsage{
			Subnet:       subnet,
			UsableIPs:    int(stats.UsableIPs),
			AllocatedIPs: int(stats.AllocatedIPs),
			AvailableIPs: int(stats.AvailableIPs),
			Utilization:  stats.Utilization,
		})

		totals.Allocations += int(stats.AllocatedIPs)
		totals.UsableIPs += int(stats.UsableIPs)
		totals.AssignedIPs += int(stats.AssignedIPs)
		totals.ReservedIPs += int(stats.ReservedIPs)
		totals.AvailableIPs += int(stats.AvailableIPs)
	}

	totals.Utilization = iputil.CalculateUtilization(totals.Allocations, totals.UsableIPs)

	return usages, totals, nil
}

// capacity orders the subnets by utilization, ties by id, and keeps the top ones and the
// nearly full ones.
func capacity(usages []SubnetUsage) Capacity {
	sorted := slices.Clone(usages)
	slices.SortFunc(sorted, func(a, b SubnetUsage) int {
		if byUtilization := cmp.Compare(b.Utilization, a.Utilization); byUtilization != 0 {
			return byUtilization
		}

		return cmp.Compare(a.Subnet.ID, b.Subnet.ID)
	})

	nearFull := make([]SubnetUsage, 0)
	for _, usage := range sorted {
		if usage.Utilization >= NearFullUtilization {
			nearFull = append(nearFull, usage)
		}
	}

	return Capacity{
		TopSubnets: sorted[:min(TopSubnetsLimit, len(sorted))],
		NearFull:   nearFull,
	}
}

func (uc *GetDashboardUseCase) discovery(ctx context.Context, subnets []*entity.Subnet, now time.Time) (Discovery, error) {
	unmanagedCounts, err := uc.discoveryRepo.CountUnmanagedBySubnet(ctx)
	if err != nil {
		return Discovery{}, err
	}

	discovery := Discovery{
		Enabled:          uc.discoveryEnabled,
		UnmanagedSubnets: make([]UnmanagedSubnet, 0),
		StaleSubnets:     make([]StaleSubnet, 0),
	}

	for _, subnet := range subnets {
		if count := unmanagedCounts[subnet.ID]; count > 0 {
			discovery.Unmanaged += count
			discovery.UnmanagedSubnets = append(discovery.UnmanagedSubnets, UnmanagedSubnet{Subnet: subnet, Unmanaged: count})
		}
	}

	slices.SortFunc(discovery.UnmanagedSubnets, func(a, b UnmanagedSubnet) int {
		if byCount := cmp.Compare(b.Unmanaged, a.Unmanaged); byCount != 0 {
			return byCount
		}

		return cmp.Compare(a.Subnet.ID, b.Subnet.ID)
	})

	// Without discovery every subnet would be listed, which says nothing.
	if !uc.discoveryEnabled {
		return discovery, nil
	}

	// The audit log is the only lasting record of the sweeps: a sweep in which no address
	// responded leaves no discovery result behind.
	lastSweeps, err := uc.auditRepo.LatestOccurredAt(ctx, entity.AuditDiscoveryFinish, entity.AuditSubnet)
	if err != nil {
		return Discovery{}, err
	}

	staleBefore := now.Add(-StaleSweepAge)

	for _, subnet := range subnets {
		lastSweep, swept := lastSweeps[subnet.ID]

		switch {
		case !swept:
			discovery.StaleSubnets = append(discovery.StaleSubnets, StaleSubnet{Subnet: subnet})
		case lastSweep.Before(staleBefore):
			discovery.StaleSubnets = append(discovery.StaleSubnets, StaleSubnet{Subnet: subnet, LastSweepAt: &lastSweep})
		}
	}

	// Never swept first, then the oldest sweep first.
	slices.SortFunc(discovery.StaleSubnets, func(a, b StaleSubnet) int {
		switch {
		case a.LastSweepAt == nil && b.LastSweepAt == nil:
			return cmp.Compare(a.Subnet.ID, b.Subnet.ID)
		case a.LastSweepAt == nil:
			return -1
		case b.LastSweepAt == nil:
			return 1
		}

		if byDate := a.LastSweepAt.Compare(*b.LastSweepAt); byDate != 0 {
			return byDate
		}

		return cmp.Compare(a.Subnet.ID, b.Subnet.ID)
	})

	return discovery, nil
}

// activity groups the events of the last ActivityDays days by the day they happened in
// the time zone of now.
func (uc *GetDashboardUseCase) activity(ctx context.Context, now time.Time) (Activity, error) {
	recent, _, err := uc.auditRepo.List(ctx, ports.AuditFilter{}, RecentEventsLimit, 0)
	if err != nil {
		return Activity{}, err
	}

	location := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, location)
	firstDay := today.AddDate(0, 0, -(ActivityDays - 1))

	occurredAt, err := uc.auditRepo.OccurredSince(ctx, firstDay)
	if err != nil {
		return Activity{}, err
	}

	perDay := make([]DayCount, ActivityDays)
	index := make(map[string]int, ActivityDays)

	for day := range ActivityDays {
		date := firstDay.AddDate(0, 0, day)
		perDay[day] = DayCount{Day: date}
		index[date.Format(time.DateOnly)] = day
	}

	for _, moment := range occurredAt {
		if day, ok := index[moment.In(location).Format(time.DateOnly)]; ok {
			perDay[day].Count++
		}
	}

	if recent == nil {
		recent = []*entity.AuditEvent{}
	}

	return Activity{Recent: recent, PerDay: perDay}, nil
}
