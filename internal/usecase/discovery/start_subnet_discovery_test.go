package discovery

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"log/slog"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/internal/usecase/actor"
	"github.com/luanmateuz/proipam/internal/usecase/audit/audittest"
	"github.com/luanmateuz/proipam/pkg/errors"
)

const (
	waitTimeout = 5 * time.Second
	waitTick    = time.Millisecond
)

var (
	allAddresses = []string{"192.168.1.1", "192.168.1.2", "192.168.1.3", "192.168.1.4", "192.168.1.5", "192.168.1.6"}
	firstBatch   = allAddresses[:4]
	secondBatch  = allAddresses[4:]
)

func testSubnet() *entity.Subnet {
	return &entity.Subnet{
		ID:        1,
		NetworkID: 1,
		Name:      "lan",
		Network:   "192.168.1.0",
		CIDR:      29,
	}
}

func testOptions() Options {
	return Options{
		Enabled:          true,
		MaxAddresses:     6,
		BatchSize:        4,
		DiscoveryTimeout: time.Second,
	}
}

type startFixture struct {
	subnetRepo    *mocks.SubnetRepositoryMock
	discoveryRepo *mocks.DiscoveryRepositoryMock
	discoverer    *mocks.DiscovererMock
	registry      *Registry
	rec           *audittest.Recorder
	inserts       *insertCollector
}

func newStartFixture(t *testing.T) *startFixture {
	t.Helper()

	return &startFixture{
		subnetRepo:    mocks.NewSubnetRepositoryMock(t),
		discoveryRepo: mocks.NewDiscoveryRepositoryMock(t),
		discoverer:    mocks.NewDiscovererMock(t),
		registry:      NewRegistry(),
		rec:           audittest.New(),
		inserts:       &insertCollector{},
	}
}

func (f *startFixture) useCase(options Options, logger *slog.Logger) *StartSubnetDiscoveryUseCase {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	return NewStartSubnetDiscoveryUseCase(
		f.subnetRepo,
		f.discoveryRepo,
		f.discoverer,
		service.NewIPCalculator(),
		f.registry,
		options,
		logger,
		f.rec.Recorder,
	)
}

func (f *startFixture) waitForSweep(t *testing.T, subnetID, wantEvents int) *Scan {
	t.Helper()

	require.Eventually(t, func() bool {
		scan := f.registry.Get(subnetID)
		return scan != nil && !scan.Running()
	}, waitTimeout, waitTick, "the sweep did not finish")

	require.Eventually(t, func() bool {
		return len(f.rec.Repo.Events()) == wantEvents
	}, waitTimeout, waitTick, "the discovery_finish event was not recorded")

	return f.registry.Get(subnetID)
}

type insertCollector struct {
	mutex   sync.Mutex
	batches [][]*entity.IPDiscovery
}

func (c *insertCollector) record(_ context.Context, ips []*entity.IPDiscovery) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.batches = append(c.batches, ips)

	return nil
}

func (c *insertCollector) Batches() [][]*entity.IPDiscovery {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return slices.Clone(c.batches)
}

func results(addresses []string, responded ...string) []ports.DiscoveryResult {
	out := make([]ports.DiscoveryResult, 0, len(addresses))

	for _, address := range addresses {
		result := ports.DiscoveryResult{IPAddress: address}

		if slices.Contains(responded, address) {
			result.Responded = true
			result.RTT = 3 * time.Millisecond
		}

		out = append(out, result)
	}

	return out
}

func finishOf(t *testing.T, event *entity.AuditEvent) finishSnapshot {
	t.Helper()

	require.Equal(t, entity.AuditDiscoveryFinish, event.Action)
	require.Equal(t, entity.AuditSubnet, event.ResourceType)
	require.Nil(t, event.Before)

	var snapshot finishSnapshot
	require.NoError(t, json.Unmarshal(event.After, &snapshot))

	return snapshot
}

type captureHandler struct {
	state *captureState
}

type captureState struct {
	mutex    sync.Mutex
	messages []string
}

func newCaptureHandler() *captureHandler {
	return &captureHandler{state: &captureState{}}
}

func (h *captureHandler) Enabled(context.Context, slog.Level) bool { return true }

func (h *captureHandler) Handle(_ context.Context, record slog.Record) error {
	h.state.mutex.Lock()
	defer h.state.mutex.Unlock()

	h.state.messages = append(h.state.messages, record.Message)

	return nil
}

func (h *captureHandler) WithAttrs([]slog.Attr) slog.Handler { return h }

func (h *captureHandler) WithGroup(string) slog.Handler { return h }

func (h *captureHandler) Logged(message string) bool {
	h.state.mutex.Lock()
	defer h.state.mutex.Unlock()

	return slices.Contains(h.state.messages, message)
}

func TestStartSubnetDiscovery_Success(t *testing.T) {
	f := newStartFixture(t)
	ctx := actor.With(context.Background(), entity.Actor{Username: "admin", TokenType: entity.TokenSession})
	subnet := testSubnet()

	release := make(chan struct{})
	releaseSecondBatch := sync.OnceFunc(func() { close(release) })
	t.Cleanup(releaseSecondBatch)

	sweepHasDeadline := make(chan bool, 1)

	f.subnetRepo.EXPECT().FindByID(ctx, 1).Return(subnet, nil).Once()
	f.discoverer.EXPECT().Discovery(mock.Anything, firstBatch).
		RunAndReturn(func(ctx context.Context, addresses []string) ([]ports.DiscoveryResult, error) {
			// Checked by the test goroutine: require must not be called from the sweep goroutine.
			_, hasDeadline := ctx.Deadline()
			sweepHasDeadline <- hasDeadline

			return results(addresses, "192.168.1.1", "192.168.1.3"), nil
		}).Once()
	f.discoverer.EXPECT().Discovery(mock.Anything, secondBatch).
		RunAndReturn(func(_ context.Context, addresses []string) ([]ports.DiscoveryResult, error) {
			<-release
			return results(addresses, "192.168.1.5"), nil
		}).Once()
	f.discoveryRepo.EXPECT().InsertDiscovery(mock.Anything, mock.Anything).RunAndReturn(f.inserts.record).Twice()
	f.discoveryRepo.EXPECT().DeleteBySubnetIDAndIPAddresses(mock.Anything, 1, []string{"192.168.1.2", "192.168.1.4", "192.168.1.6"}).Return(nil).Once()

	before := time.Now()

	output, err := f.useCase(testOptions(), nil).Execute(ctx, StartSubnetDiscoveryInput{SubnetID: 1})

	require.NoError(t, err)
	require.Same(t, subnet, output.Subnet)
	require.Equal(t, 1, output.Scan.SubnetID)
	require.Equal(t, ScanRunning, output.Scan.Status)
	require.Equal(t, 6, output.Scan.TotalAddresses)

	events := f.rec.Repo.Events()
	require.Len(t, events, 1)
	start := events[0]
	require.Equal(t, entity.AuditDiscoveryStart, start.Action)
	require.Equal(t, entity.AuditSubnet, start.ResourceType)
	require.Equal(t, 1, start.ResourceID)
	require.Equal(t, "admin", start.Actor)
	require.Equal(t, entity.AuditCredentialSession, start.Credential)
	require.Nil(t, start.Before)
	require.JSONEq(t, `{"subnet":"192.168.1.0/29","status":"running","totalAddresses":6}`, string(start.After))
	require.Zero(t, f.rec.Tx.Calls(), "Record does not open a transaction")

	require.Eventually(t, func() bool {
		return f.registry.Get(1).DiscoveredCount == 4
	}, waitTimeout, waitTick)

	require.True(t, <-sweepHasDeadline, "the sweep must run with a deadline")

	scan := f.registry.Get(1)
	require.True(t, scan.Running())
	require.Equal(t, 2, scan.RespondedCount)

	releaseSecondBatch()

	scan = f.waitForSweep(t, 1, 2)
	require.Equal(t, ScanCompleted, scan.Status)
	require.Equal(t, 6, scan.TotalAddresses)
	require.Equal(t, 6, scan.DiscoveredCount)
	require.Equal(t, 3, scan.RespondedCount)
	require.NotNil(t, scan.FinishedAt)
	require.Empty(t, scan.Error)

	finish := f.rec.Repo.Events()[1]
	require.Equal(t, 1, finish.ResourceID)
	require.Equal(t, "admin", finish.Actor, "the sweep keeps the author of the request")
	require.Equal(t, entity.AuditCredentialSession, finish.Credential)

	snapshot := finishOf(t, finish)
	require.Equal(t, "192.168.1.0/29", snapshot.Subnet)
	require.Equal(t, ScanCompleted, snapshot.Status)
	require.Equal(t, 6, snapshot.TotalAddresses)
	require.Equal(t, 3, snapshot.RespondedCount)
	require.Equal(t, []string{"192.168.1.1", "192.168.1.3", "192.168.1.5"}, snapshot.RespondedIPs)
	require.GreaterOrEqual(t, snapshot.DurationMs, int64(0))
	require.Empty(t, snapshot.Error)

	batches := f.inserts.Batches()
	require.Len(t, batches, 2)
	require.Len(t, batches[0], 4)
	require.Len(t, batches[1], 2)

	responded := map[string]bool{"192.168.1.1": true, "192.168.1.3": true, "192.168.1.5": true}

	var saved []string

	for _, batch := range batches {
		for _, ip := range batch {
			saved = append(saved, ip.IPAddress)

			require.Equal(t, 1, ip.SubnetID)
			require.Equal(t, responded[ip.IPAddress], ip.Responded, ip.IPAddress)
			require.False(t, ip.DiscoveredAt.Before(before))

			if ip.Responded {
				require.Equal(t, 3*time.Millisecond, ip.RTT)
			} else {
				require.Zero(t, ip.RTT)
			}
		}
	}

	require.Equal(t, allAddresses, saved)
}

func TestStartSubnetDiscovery_SingleBatchSurvivesRequestCancel(t *testing.T) {
	f := newStartFixture(t)
	ctx, cancel := context.WithCancel(actor.With(context.Background(), entity.Actor{Username: "automation", TokenType: entity.TokenAPI}))
	defer cancel()

	release := make(chan struct{})
	releaseSweep := sync.OnceFunc(func() { close(release) })
	t.Cleanup(releaseSweep)

	sweepCtxErr := make(chan error, 1)

	options := testOptions()
	options.BatchSize = 0 // every address in one batch
	options.DiscoveryTimeout = 0

	f.subnetRepo.EXPECT().FindByID(ctx, 1).Return(testSubnet(), nil).Once()
	f.discoverer.EXPECT().Discovery(mock.Anything, allAddresses).
		RunAndReturn(func(ctx context.Context, addresses []string) ([]ports.DiscoveryResult, error) {
			<-release
			sweepCtxErr <- ctx.Err()

			return results(addresses), nil
		}).Once()
	f.discoveryRepo.EXPECT().InsertDiscovery(mock.Anything, mock.Anything).RunAndReturn(f.inserts.record).Once()
	f.discoveryRepo.EXPECT().DeleteBySubnetIDAndIPAddresses(mock.Anything, 1, allAddresses).Return(nil).Once()

	_, err := f.useCase(options, nil).Execute(ctx, StartSubnetDiscoveryInput{SubnetID: 1})
	require.NoError(t, err)

	// The HTTP request ends before the sweep does.
	cancel()
	releaseSweep()

	scan := f.waitForSweep(t, 1, 2)
	require.NoError(t, <-sweepCtxErr, "cancelling the request must not cancel the sweep")
	require.Equal(t, ScanCompleted, scan.Status)
	require.Equal(t, 6, scan.DiscoveredCount)
	require.Zero(t, scan.RespondedCount)

	batches := f.inserts.Batches()
	require.Len(t, batches, 1)
	require.Len(t, batches[0], 6)

	finish := f.rec.Repo.Events()[1]
	require.Equal(t, "automation", finish.Actor)
	require.Equal(t, entity.AuditCredentialAPI, finish.Credential)

	snapshot := finishOf(t, finish)
	require.Equal(t, ScanCompleted, snapshot.Status)
	require.Zero(t, snapshot.RespondedCount)
	require.Empty(t, snapshot.RespondedIPs)
}

func TestStartSubnetDiscovery_FinishEventIsJSONArrayWhenNothingResponds(t *testing.T) {
	f := newStartFixture(t)
	ctx := context.Background()

	f.subnetRepo.EXPECT().FindByID(ctx, 1).Return(testSubnet(), nil).Once()
	f.discoverer.EXPECT().Discovery(mock.Anything, mock.Anything).
		RunAndReturn(func(_ context.Context, addresses []string) ([]ports.DiscoveryResult, error) {
			return results(addresses), nil
		}).Twice()
	f.discoveryRepo.EXPECT().InsertDiscovery(mock.Anything, mock.Anything).Return(nil).Twice()
	f.discoveryRepo.EXPECT().DeleteBySubnetIDAndIPAddresses(mock.Anything, 1, allAddresses).Return(nil).Once()

	_, err := f.useCase(testOptions(), nil).Execute(ctx, StartSubnetDiscoveryInput{SubnetID: 1})
	require.NoError(t, err)

	f.waitForSweep(t, 1, 2)

	finish := f.rec.Repo.Events()[1]
	require.Equal(t, entity.AuditActorAnonymous, finish.Actor)
	require.Equal(t, entity.AuditCredentialNone, finish.Credential)

	var raw map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(finish.After, &raw))
	require.JSONEq(t, `[]`, string(raw["respondedIPs"]))
	_, hasError := raw["error"]
	require.False(t, hasError, "error is omitted when the sweep succeeds")
}

func TestStartSubnetDiscovery_DiscovererErrorOnFirstBatch(t *testing.T) {
	f := newStartFixture(t)
	ctx := context.Background()

	discoverErr := stderrors.New("icmp socket: operation not permitted")

	f.subnetRepo.EXPECT().FindByID(ctx, 1).Return(testSubnet(), nil).Once()
	f.discoverer.EXPECT().Discovery(mock.Anything, firstBatch).Return(nil, discoverErr).Once()

	output, err := f.useCase(testOptions(), nil).Execute(ctx, StartSubnetDiscoveryInput{SubnetID: 1})
	require.NoError(t, err)
	require.True(t, output.Scan.Running())

	scan := f.waitForSweep(t, 1, 2)
	require.Equal(t, ScanFailed, scan.Status)
	require.Equal(t, discoverErr.Error(), scan.Error)
	require.NotNil(t, scan.FinishedAt)
	require.Zero(t, scan.DiscoveredCount)
	require.Zero(t, scan.RespondedCount)

	snapshot := finishOf(t, f.rec.Repo.Events()[1])
	require.Equal(t, ScanFailed, snapshot.Status)
	require.Equal(t, discoverErr.Error(), snapshot.Error)
	require.Equal(t, 6, snapshot.TotalAddresses)
	require.Zero(t, snapshot.RespondedCount)
	require.Empty(t, snapshot.RespondedIPs)
}

func TestStartSubnetDiscovery_DiscovererErrorOnSecondBatch(t *testing.T) {
	f := newStartFixture(t)
	ctx := context.Background()

	discoverErr := stderrors.New("context deadline exceeded")

	f.subnetRepo.EXPECT().FindByID(ctx, 1).Return(testSubnet(), nil).Once()
	f.discoverer.EXPECT().Discovery(mock.Anything, firstBatch).Return(results(firstBatch, "192.168.1.2"), nil).Once()
	f.discoverer.EXPECT().Discovery(mock.Anything, secondBatch).Return(nil, discoverErr).Once()
	f.discoveryRepo.EXPECT().InsertDiscovery(mock.Anything, mock.Anything).RunAndReturn(f.inserts.record).Once()

	_, err := f.useCase(testOptions(), nil).Execute(ctx, StartSubnetDiscoveryInput{SubnetID: 1})
	require.NoError(t, err)

	scan := f.waitForSweep(t, 1, 2)
	require.Equal(t, ScanFailed, scan.Status)
	require.Equal(t, discoverErr.Error(), scan.Error)
	require.Equal(t, 4, scan.DiscoveredCount)
	require.Equal(t, 1, scan.RespondedCount)

	require.Len(t, f.inserts.Batches(), 1)

	snapshot := finishOf(t, f.rec.Repo.Events()[1])
	require.Equal(t, ScanFailed, snapshot.Status)
	require.Equal(t, discoverErr.Error(), snapshot.Error)
	require.Equal(t, 1, snapshot.RespondedCount)
	require.Equal(t, []string{"192.168.1.2"}, snapshot.RespondedIPs)
}

func TestStartSubnetDiscovery_InsertError(t *testing.T) {
	f := newStartFixture(t)
	ctx := context.Background()

	insertErr := errors.NewInternalError("database is locked", nil)

	f.subnetRepo.EXPECT().FindByID(ctx, 1).Return(testSubnet(), nil).Once()
	f.discoverer.EXPECT().Discovery(mock.Anything, firstBatch).Return(results(firstBatch, "192.168.1.2"), nil).Once()
	f.discoveryRepo.EXPECT().InsertDiscovery(mock.Anything, mock.Anything).Return(insertErr).Once()

	_, err := f.useCase(testOptions(), nil).Execute(ctx, StartSubnetDiscoveryInput{SubnetID: 1})
	require.NoError(t, err)

	scan := f.waitForSweep(t, 1, 2)
	require.Equal(t, ScanFailed, scan.Status)
	require.Equal(t, insertErr.Error(), scan.Error)
	require.Zero(t, scan.DiscoveredCount, "an unsaved batch is not counted")
	require.Zero(t, scan.RespondedCount)

	snapshot := finishOf(t, f.rec.Repo.Events()[1])
	require.Equal(t, ScanFailed, snapshot.Status)
	require.Equal(t, insertErr.Error(), snapshot.Error)
	require.Zero(t, snapshot.RespondedCount)
	require.Empty(t, snapshot.RespondedIPs)
}

func TestStartSubnetDiscovery_FinishEventFailureIsLogged(t *testing.T) {
	f := newStartFixture(t)
	ctx := context.Background()
	handler := newCaptureHandler()

	release := make(chan struct{})
	releaseSweep := sync.OnceFunc(func() { close(release) })
	t.Cleanup(releaseSweep)

	options := testOptions()
	options.BatchSize = 0

	f.subnetRepo.EXPECT().FindByID(ctx, 1).Return(testSubnet(), nil).Once()
	f.discoverer.EXPECT().Discovery(mock.Anything, allAddresses).
		RunAndReturn(func(_ context.Context, addresses []string) ([]ports.DiscoveryResult, error) {
			<-release
			return results(addresses), nil
		}).Once()
	f.discoveryRepo.EXPECT().InsertDiscovery(mock.Anything, mock.Anything).Return(nil).Once()
	f.discoveryRepo.EXPECT().DeleteBySubnetIDAndIPAddresses(mock.Anything, 1, allAddresses).Return(nil).Once()

	_, err := f.useCase(options, slog.New(handler)).Execute(ctx, StartSubnetDiscoveryInput{SubnetID: 1})
	require.NoError(t, err)
	require.Len(t, f.rec.Repo.Events(), 1)

	f.rec.Repo.FailInsert(errors.NewInternalError("database is locked", nil))
	releaseSweep()

	require.Eventually(t, func() bool {
		return handler.Logged("failed to record the discovery_finish audit event")
	}, waitTimeout, waitTick)

	scan := f.registry.Get(1)
	require.Equal(t, ScanCompleted, scan.Status)
	require.Len(t, f.rec.Repo.Events(), 1)
	require.True(t, handler.Logged("discovery sweep started"))
	require.True(t, handler.Logged("discovery sweep finished"))
}

func TestStartSubnetDiscovery_Disabled(t *testing.T) {
	f := newStartFixture(t)

	options := testOptions()
	options.Enabled = false

	output, err := f.useCase(options, nil).Execute(context.Background(), StartSubnetDiscoveryInput{SubnetID: 1})

	require.Nil(t, output)

	var ruleErr *errors.CoreRuleError
	require.ErrorAs(t, err, &ruleErr)
	require.Equal(t, "discovery_disabled", ruleErr.Rule)
	require.Nil(t, f.registry.Get(1))
	require.Empty(t, f.rec.Repo.Events())
}

func TestStartSubnetDiscovery_SubnetNotFound(t *testing.T) {
	f := newStartFixture(t)
	ctx := context.Background()

	f.subnetRepo.EXPECT().FindByID(ctx, 99).Return(nil, errors.NewNotFoundError(99, "subnet")).Once()

	output, err := f.useCase(testOptions(), nil).Execute(ctx, StartSubnetDiscoveryInput{SubnetID: 99})

	require.Nil(t, output)

	var notFoundErr *errors.NotFoundError
	require.ErrorAs(t, err, &notFoundErr)
	require.Equal(t, 99, notFoundErr.ID)
	require.Nil(t, f.registry.Get(99))
	require.Empty(t, f.rec.Repo.Events())
}

func TestStartSubnetDiscovery_SubnetRules(t *testing.T) {
	testCases := []struct {
		name         string
		network      string
		cidr         int
		maxAddresses int
		wantRule     string
	}{
		{name: "/31 has no usable address", network: "192.168.1.0", cidr: 31, maxAddresses: 256, wantRule: "nothing_to_discovery"},
		{name: "/32 has no usable address", network: "192.168.1.1", cidr: 32, maxAddresses: 256, wantRule: "nothing_to_discovery"},
		{name: "/24 above max addresses", network: "192.168.1.0", cidr: 24, maxAddresses: 253, wantRule: "subnet_too_large"},
		{name: "/29 above max addresses", network: "192.168.1.0", cidr: 29, maxAddresses: 5, wantRule: "subnet_too_large"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			f := newStartFixture(t)
			ctx := context.Background()

			subnet := testSubnet()
			subnet.Network = tc.network
			subnet.CIDR = tc.cidr

			options := testOptions()
			options.MaxAddresses = tc.maxAddresses

			f.subnetRepo.EXPECT().FindByID(ctx, 1).Return(subnet, nil).Once()

			output, err := f.useCase(options, nil).Execute(ctx, StartSubnetDiscoveryInput{SubnetID: 1})

			require.Nil(t, output)

			var ruleErr *errors.CoreRuleError
			require.ErrorAs(t, err, &ruleErr)
			require.Equal(t, tc.wantRule, ruleErr.Rule)
			require.Nil(t, f.registry.Get(1))
			require.Empty(t, f.rec.Repo.Events())
		})
	}
}

func TestStartSubnetDiscovery_AlreadyRunning(t *testing.T) {
	f := newStartFixture(t)
	ctx := context.Background()

	running, accepted := f.registry.Begin(1, 6)
	require.True(t, accepted)

	f.subnetRepo.EXPECT().FindByID(ctx, 1).Return(testSubnet(), nil).Once()

	output, err := f.useCase(testOptions(), nil).Execute(ctx, StartSubnetDiscoveryInput{SubnetID: 1})

	require.Nil(t, output)

	var conflictErr *errors.ConflictError
	require.ErrorAs(t, err, &conflictErr)
	require.Equal(t, "discovery", conflictErr.Resource)

	require.Equal(t, running, f.registry.Get(1))
	require.Empty(t, f.rec.Repo.Events())
}

func TestStartSubnetDiscovery_StartEventFailure(t *testing.T) {
	f := newStartFixture(t)
	ctx := context.Background()

	insertErr := errors.NewInternalError("database is locked", nil)
	f.rec.Repo.FailInsert(insertErr)

	f.subnetRepo.EXPECT().FindByID(ctx, 1).Return(testSubnet(), nil).Once()

	output, err := f.useCase(testOptions(), nil).Execute(ctx, StartSubnetDiscoveryInput{SubnetID: 1})

	require.Nil(t, output)

	var internalErr *errors.InternalError
	require.ErrorAs(t, err, &internalErr)
	require.Same(t, insertErr, internalErr)

	scan := f.registry.Get(1)
	require.Equal(t, ScanFailed, scan.Status)
	require.Equal(t, "failed to record the audit event", scan.Error)

	_, accepted := f.registry.Begin(1, 6)
	require.True(t, accepted)
}

func TestStartSubnetDiscovery_SweepDeadline(t *testing.T) {
	testCases := []struct {
		name             string
		batchSize        int
		discoveryTimeout time.Duration
		addresses        int
		want             time.Duration
	}{
		{name: "two batches", batchSize: 4, discoveryTimeout: time.Second, addresses: 6, want: 2*time.Second*2 + 30*time.Second},
		{name: "exact batches", batchSize: 3, discoveryTimeout: time.Second, addresses: 6, want: 2*time.Second*2 + 30*time.Second},
		{name: "batch size zero is one batch", batchSize: 0, discoveryTimeout: time.Second, addresses: 254, want: 1*time.Second*2 + 30*time.Second},
		{name: "default discovery timeout", batchSize: 4, discoveryTimeout: 0, addresses: 4, want: 1*2*time.Second*2 + 30*time.Second},
		{name: "negative discovery timeout uses default", batchSize: 10, discoveryTimeout: -time.Second, addresses: 30, want: 3*2*time.Second*2 + 30*time.Second},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			f := newStartFixture(t)

			options := testOptions()
			options.BatchSize = tc.batchSize
			options.DiscoveryTimeout = tc.discoveryTimeout

			require.Equal(t, tc.want, f.useCase(options, nil).sweepDeadline(tc.addresses))
		})
	}
}

func TestStartSubnetDiscovery_RemoveSilentError(t *testing.T) {
	f := newStartFixture(t)
	ctx := context.Background()

	deleteErr := errors.NewInternalError("database is locked", nil)

	options := testOptions()
	options.BatchSize = 0

	f.subnetRepo.EXPECT().FindByID(ctx, 1).Return(testSubnet(), nil).Once()
	f.discoverer.EXPECT().Discovery(mock.Anything, allAddresses).Return(results(allAddresses, "192.168.1.1"), nil).Once()
	f.discoveryRepo.EXPECT().InsertDiscovery(mock.Anything, mock.Anything).Return(nil).Once()
	f.discoveryRepo.EXPECT().DeleteBySubnetIDAndIPAddresses(mock.Anything, 1, allAddresses[1:]).Return(deleteErr).Once()

	_, err := f.useCase(options, nil).Execute(ctx, StartSubnetDiscoveryInput{SubnetID: 1})
	require.NoError(t, err)

	scan := f.waitForSweep(t, 1, 2)
	require.Equal(t, ScanFailed, scan.Status)
	require.Equal(t, deleteErr.Error(), scan.Error)
	require.Equal(t, 6, scan.DiscoveredCount, "the saved batch is still counted")
	require.Equal(t, 1, scan.RespondedCount)

	snapshot := finishOf(t, f.rec.Repo.Events()[1])
	require.Equal(t, ScanFailed, snapshot.Status)
	require.Equal(t, deleteErr.Error(), snapshot.Error)
	require.Equal(t, 1, snapshot.RespondedCount)
	require.Equal(t, []string{"192.168.1.1"}, snapshot.RespondedIPs)
}
