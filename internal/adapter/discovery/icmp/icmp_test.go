package icmp

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNew_Defaults(t *testing.T) {
	discoverer := New(Options{})

	require.Equal(t, defaultTimeout, discoverer.timeout)
	require.Equal(t, defaultBatchSize, discoverer.batchSize)
	require.False(t, discoverer.preferRaw)
}

func TestNew_NegativeValuesFallBackDefaults(t *testing.T) {
	discoverer := New(Options{Timeout: -time.Second, BatchSize: -15})

	require.Equal(t, defaultTimeout, discoverer.timeout)
	require.Equal(t, defaultBatchSize, discoverer.batchSize)
	require.False(t, discoverer.preferRaw)
}

func newTestDiscoverer(t *testing.T, options Options) *Discoverer {
	t.Helper()

	discoverer := New(options)

	node, err := discoverer.Check()
	if err != nil {
		t.Skipf("no discover socket available in this environment: %v", err)
	}

	t.Logf("discovering in %s mode", node)

	return discoverer
}

// silentAddress is in TEST-NET-1 (RFC 5737).
const silentAddress = "192.0.2.1"

func TestDiscoveryICMP_LoopbackResponds(t *testing.T) {
	discoverer := newTestDiscoverer(t, Options{Timeout: 2 * time.Second})

	results, err := discoverer.Discovery(context.Background(), []string{"127.0.0.1"})

	require.NoError(t, err)
	require.Len(t, results, 1)
	require.Equal(t, "127.0.0.1", results[0].IPAddress)
	require.True(t, results[0].Responded, "loopback must answer its own echo request")
	require.Positive(t, results[0].RTT, "a reply must a round trip time")
}

func TestDiscoveryICMP_SilentAddress(t *testing.T) {
	discoverer := newTestDiscoverer(t, Options{Timeout: 2 * time.Second})

	results, err := discoverer.Discovery(context.Background(), []string{silentAddress})

	require.NoError(t, err, "a silent address is a result, not an error")
	require.Len(t, results, 1)
}

func TestDiscoveryICMP_IPAddresses(t *testing.T) {
	discoverer := newTestDiscoverer(t, Options{Timeout: 2 * time.Second})

	addresses := []string{"127.0.0.1", "127.0.0.2", "127.0.0.3", "127.0.0.4", "127.0.0.5"}

	started := time.Now()
	results, err := discoverer.Discovery(context.Background(), addresses)
	elapsed := time.Since(started)

	require.NoError(t, err)
	require.Len(t, results, len(addresses))

	responded := map[string]bool{}
	for _, result := range results {
		responded[result.IPAddress] = result.Responded
	}

	for _, ip := range addresses {
		require.True(t, responded[ip])
	}

	require.Less(t, elapsed, 2*time.Second, "batch must be bounded by a single timeout")
}

func TestDiscoveryICMP_LogsSendFailures(t *testing.T) {
	buffer := &bytes.Buffer{}
	logger := slog.New(slog.NewJSONHandler(buffer, nil))

	discoverer := newTestDiscoverer(t, Options{Timeout: 200 * time.Millisecond, Logger: logger})

	results, err := discoverer.Discovery(context.Background(), []string{"255.255.255.255", "127.0.0.1"})

	require.NoError(t, err, "a send failure is logged, the sweep goes on")
	require.Len(t, results, 2)
	require.False(t, results[0].Responded)

	record := map[string]any{}
	require.NoError(t, json.Unmarshal(buffer.Bytes(), &record), "one WARN record is expected: %s", buffer.String())
	require.Equal(t, "WARN", record["level"])
	require.Equal(t, "icmp echo requests could not be sent", record["msg"])
	require.Equal(t, "icmp", record["component"])
	require.InDelta(t, 1, record["failed"], 0)
	require.InDelta(t, 2, record["addresses"], 0)
	require.NotEmpty(t, record["error"])
}

func TestDiscoveryICMP_DoesNotLogWhenEverythingIsSent(t *testing.T) {
	buffer := &bytes.Buffer{}
	logger := slog.New(slog.NewJSONHandler(buffer, nil))

	discoverer := newTestDiscoverer(t, Options{Timeout: 200 * time.Millisecond, Logger: logger})

	_, err := discoverer.Discovery(context.Background(), []string{"127.0.0.1"})

	require.NoError(t, err)
	require.Empty(t, buffer.String())
}

func TestDiscoveryICMP_EmptyInput(t *testing.T) {
	discoverer := New(Options{})

	results, err := discoverer.Discovery(context.Background(), nil)

	require.NoError(t, err)
	require.Empty(t, results, "no addresses means no work and no socket")
}

func TestDiscoveryICMP_NoIPv4(t *testing.T) {
	tests := []string{"no-ipv4", "", "::1", "192.168.1.300"}

	for _, address := range tests {
		t.Run(address, func(t *testing.T) {
			discoverer := newTestDiscoverer(t, Options{Timeout: 200 * time.Millisecond})

			results, err := discoverer.Discovery(context.Background(), []string{address})

			require.Error(t, err)
			require.Nil(t, results)
			require.Contains(t, err.Error(), "not an IPv4 address")
		})
	}
}
