package discovery

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestScan_Running(t *testing.T) {
	require.True(t, (&Scan{Status: ScanRunning}).Running())
	require.False(t, (&Scan{Status: ScanCompleted}).Running())
	require.False(t, (&Scan{Status: ScanFailed}).Running())
}

func TestRegistry_BeginNewScan(t *testing.T) {
	registry := NewRegistry()
	before := time.Now()

	scan, accepted := registry.Begin(1, 6)

	require.True(t, accepted)
	require.Equal(t, 1, scan.SubnetID)
	require.Equal(t, ScanRunning, scan.Status)
	require.Equal(t, 6, scan.TotalAddresses)
	require.Zero(t, scan.DiscoveredCount)
	require.Zero(t, scan.RespondedCount)
	require.False(t, scan.StartedAt.Before(before))
	require.Nil(t, scan.FinishedAt)
	require.Empty(t, scan.Error)
}

func TestRegistry_BeginRejectsSecondRunningScan(t *testing.T) {
	registry := NewRegistry()

	first, accepted := registry.Begin(1, 6)
	require.True(t, accepted)

	second, accepted := registry.Begin(1, 99)

	require.False(t, accepted)

	require.Equal(t, first, second)
	require.Equal(t, 6, second.TotalAddresses)
	require.Equal(t, 6, registry.Get(1).TotalAddresses)
}

func TestRegistry_BeginIsPerSubnet(t *testing.T) {
	registry := NewRegistry()

	_, accepted := registry.Begin(1, 6)
	require.True(t, accepted)

	_, accepted = registry.Begin(2, 14)
	require.True(t, accepted)

	require.Equal(t, 6, registry.Get(1).TotalAddresses)
	require.Equal(t, 14, registry.Get(2).TotalAddresses)
}

func TestRegistry_BeginAfterFinish(t *testing.T) {
	testCases := []struct {
		name   string
		finish func(registry *Registry)
	}{
		{name: "after complete", finish: func(registry *Registry) { registry.Complete(1) }},
		{name: "after fail", finish: func(registry *Registry) { registry.Fail(1, "timeout") }},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			registry := NewRegistry()

			_, accepted := registry.Begin(1, 6)
			require.True(t, accepted)

			registry.Progress(1, 6, 2)
			tc.finish(registry)

			scan, accepted := registry.Begin(1, 6)

			require.True(t, accepted)
			require.Equal(t, ScanRunning, scan.Status)
			require.Zero(t, scan.DiscoveredCount)
			require.Zero(t, scan.RespondedCount)
			require.Nil(t, scan.FinishedAt)
			require.Empty(t, scan.Error)
		})
	}
}

func TestRegistry_ProgressAccumulates(t *testing.T) {
	registry := NewRegistry()
	registry.Begin(1, 6)

	registry.Progress(1, 4, 1)
	registry.Progress(1, 2, 2)

	scan := registry.Get(1)
	require.Equal(t, 6, scan.DiscoveredCount)
	require.Equal(t, 3, scan.RespondedCount)
	require.Equal(t, ScanRunning, scan.Status)
}

func TestRegistry_Complete(t *testing.T) {
	registry := NewRegistry()
	registry.Begin(1, 6)
	before := time.Now()

	registry.Complete(1)

	scan := registry.Get(1)
	require.Equal(t, ScanCompleted, scan.Status)
	require.False(t, scan.Running())
	require.NotNil(t, scan.FinishedAt)
	require.False(t, scan.FinishedAt.Before(before))
	require.Empty(t, scan.Error)
}

func TestRegistry_Fail(t *testing.T) {
	registry := NewRegistry()
	registry.Begin(1, 6)

	registry.Fail(1, "discoverer exploded")

	scan := registry.Get(1)
	require.Equal(t, ScanFailed, scan.Status)
	require.False(t, scan.Running())
	require.NotNil(t, scan.FinishedAt)
	require.Equal(t, "discoverer exploded", scan.Error)
}

func TestRegistry_UnknownSubnet(t *testing.T) {
	registry := NewRegistry()

	require.Nil(t, registry.Get(1))

	registry.Progress(1, 4, 1)
	registry.Complete(1)
	registry.Fail(1, "reason")

	require.Nil(t, registry.Get(1))
}

func TestRegistry_GetReturnsCopy(t *testing.T) {
	registry := NewRegistry()
	registry.Begin(1, 6)
	registry.Progress(1, 2, 1)
	registry.Complete(1)

	scan := registry.Get(1)
	finishedAt := *scan.FinishedAt

	scan.Status = ScanFailed
	scan.DiscoveredCount = 100
	scan.Error = "changed"
	*scan.FinishedAt = finishedAt.Add(time.Hour)

	again := registry.Get(1)
	require.Equal(t, ScanCompleted, again.Status)
	require.Equal(t, 2, again.DiscoveredCount)
	require.Empty(t, again.Error)
	require.Equal(t, finishedAt, *again.FinishedAt)
	require.NotSame(t, scan.FinishedAt, again.FinishedAt)
}

func TestRegistry_BeginReturnsCopy(t *testing.T) {
	registry := NewRegistry()

	scan, _ := registry.Begin(1, 6)
	scan.Status = ScanCompleted
	scan.TotalAddresses = 0

	stored := registry.Get(1)
	require.Equal(t, ScanRunning, stored.Status)
	require.Equal(t, 6, stored.TotalAddresses)

	running, accepted := registry.Begin(1, 6)
	require.False(t, accepted)
	running.Status = ScanFailed

	require.Equal(t, ScanRunning, registry.Get(1).Status)
}

func TestRegistry_ConcurrentBeginAcceptsOne(t *testing.T) {
	registry := NewRegistry()

	const goroutines = 50

	var (
		wg       sync.WaitGroup
		mutex    sync.Mutex
		accepted int
	)

	start := make(chan struct{})

	for range goroutines {
		wg.Go(func() {
			<-start

			if _, ok := registry.Begin(1, 6); ok {
				mutex.Lock()
				accepted++
				mutex.Unlock()
			}
		})
	}

	close(start)
	wg.Wait()

	require.Equal(t, 1, accepted)
}

func TestRegistry_ConcurrentUse(t *testing.T) {
	registry := NewRegistry()

	const (
		subnets   = 4
		workers   = 8
		perWorker = 100
	)

	for subnetID := 1; subnetID <= subnets; subnetID++ {
		registry.Begin(subnetID, workers*perWorker)
	}

	var wg sync.WaitGroup

	for subnetID := 1; subnetID <= subnets; subnetID++ {
		for range workers {
			wg.Go(func() {
				for range perWorker {
					registry.Progress(subnetID, 1, 1)
					_ = registry.Get(subnetID)
					registry.Begin(subnetID, 0)
				}
			})
		}
	}

	wg.Wait()

	for subnetID := 1; subnetID <= subnets; subnetID++ {
		scan := registry.Get(subnetID)
		require.Equal(t, ScanRunning, scan.Status)
		require.Equal(t, workers*perWorker, scan.TotalAddresses)
		require.Equal(t, workers*perWorker, scan.DiscoveredCount)
		require.Equal(t, workers*perWorker, scan.RespondedCount)
	}

	for subnetID := 1; subnetID <= subnets; subnetID++ {
		wg.Go(func() { registry.Complete(subnetID) })
		wg.Go(func() { registry.Fail(subnetID, "reason") })
		wg.Go(func() { _ = registry.Get(subnetID) })
	}

	wg.Wait()

	for subnetID := 1; subnetID <= subnets; subnetID++ {
		require.False(t, registry.Get(subnetID).Running())
	}
}
