package entity

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewNetwork_Success(t *testing.T) {
	organizationID := 1
	network := "192.168.0.0"
	cidr := 24
	description := "Test Network"
	tags := []string{"production", "web"}

	result, err := NewNetwork(organizationID, network, cidr, description, tags)

	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, organizationID, result.OrganizationID)
	assert.Equal(t, network, result.Network)
	assert.Equal(t, cidr, result.CIDR)
	assert.Equal(t, description, result.Description)
	assert.Equal(t, tags, result.Tags)
	assert.False(t, result.CreatedAt.IsZero())
	assert.False(t, result.UpdatedAt.IsZero())
}

func TestNewNetwork_TrimWhitespace(t *testing.T) {
	organizationID := 1
	network := "  10.0.0.0  "
	cidr := 16
	description := "  Test Description  "
	tags := []string{"  tag1  ", "tag2"}

	result, err := NewNetwork(organizationID, network, cidr, description, tags)

	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, "10.0.0.0", result.Network)
	assert.Equal(t, "Test Description", result.Description)
	assert.Equal(t, []string{"tag1", "tag2"}, result.Tags)
}

func TestNewNetwork_EmptyTags(t *testing.T) {
	organizationID := 1
	network := "172.16.0.0"
	cidr := 12
	description := "Test"
	tags := []string{"", "  ", "valid-tag", ""}

	result, err := NewNetwork(organizationID, network, cidr, description, tags)

	require.NoError(t, err)
	require.NotNil(t, result)

	// Only valid-tag should remain
	assert.Equal(t, []string{"valid-tag"}, result.Tags)
}

func TestNewNetwork_InvalidOrganizationID(t *testing.T) {
	testCases := []struct {
		name           string
		organizationID int
	}{
		{"Zero organization ID", 0},
		{"Negative organization ID", -1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewNetwork(tc.organizationID, "10.0.0.0", 8, "Test", nil)

			require.Error(t, err)
			require.Nil(t, result)
			assert.Contains(t, err.Error(), "organization id is required")
		})
	}
}

func TestNewNetwork_InvalidIPAddress(t *testing.T) {
	testCases := []struct {
		name    string
		network string
	}{
		{"Empty IP", ""},
		{"Invalid format", "999.999.999.999"},
		{"Not an IP", "not-an-ip"},
		{"Incomplete IP", "192.168.1"},
		{"Too many octets", "192.168.1.1.1"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewNetwork(1, tc.network, 24, "Test", nil)

			require.Error(t, err)
			require.Nil(t, result)
			assert.Contains(t, err.Error(), "network")
		})
	}
}

func TestNewNetwork_InvalidCIDR(t *testing.T) {
	testCases := []struct {
		name string
		cidr int
	}{
		{"Negative CIDR", -1},
		{"CIDR too large", 33},
		{"Zero CIDR", 0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewNetwork(1, "10.0.0.0", tc.cidr, "Test", nil)

			require.Error(t, err)
			require.Nil(t, result)
			assert.Contains(t, err.Error(), "cidr")
		})
	}
}

func TestNewNetwork_NetworkNotAlignedToCIDR(t *testing.T) {
	testCases := []struct {
		name            string
		network         string
		cidr            int
		expectedNetwork string
	}{
		{
			name:            "Host IP instead of network",
			network:         "192.168.1.5",
			cidr:            24,
			expectedNetwork: "192.168.1.0",
		},
		{
			name:            "Misaligned /16 network",
			network:         "10.1.0.0",
			cidr:            16,
			expectedNetwork: "10.1.0.0",
		},
		{
			name:            "Misaligned /8 network",
			network:         "172.16.0.0",
			cidr:            8,
			expectedNetwork: "172.0.0.0",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewNetwork(1, tc.network, tc.cidr, "Test", nil)

			if tc.network == tc.expectedNetwork {
				require.NoError(t, err)
				require.NotNil(t, result)
			} else {
				require.Error(t, err)
				require.Nil(t, result)
				assert.Contains(t, err.Error(), "network address does not match CIDR boundary")
				assert.Contains(t, err.Error(), tc.expectedNetwork)
			}
		})
	}
}

func TestNetwork_Update(t *testing.T) {
	network, _ := NewNetwork(1, "10.0.0.0", 8, "Original Description", []string{"old-tag"})
	originalCreatedAt := network.CreatedAt
	originalUpdatedAt := network.UpdatedAt

	// Wait a bit to ensure UpdatedAt changes
	time.Sleep(10 * time.Millisecond)

	newDescription := "Updated Description"
	newTags := []string{"new-tag-1", "new-tag-2"}

	network.Update(newDescription, newTags)

	assert.Equal(t, newDescription, network.Description)
	assert.Equal(t, newTags, network.Tags)
	assert.Equal(t, originalCreatedAt, network.CreatedAt, "CreatedAt should not change")
	assert.True(t, network.UpdatedAt.After(originalUpdatedAt), "UpdatedAt should be updated")
}

func TestNetwork_Update_TrimWhitespace(t *testing.T) {
	network, _ := NewNetwork(1, "10.0.0.0", 8, "Original", []string{"old"})

	network.Update("  New Description  ", []string{"  tag1  ", "", "tag2"})

	assert.Equal(t, "New Description", network.Description)
	assert.Equal(t, []string{"tag1", "tag2"}, network.Tags)
}

func TestNetwork_GetCIDRNotation(t *testing.T) {
	testCases := []struct {
		name     string
		network  string
		cidr     int
		expected string
	}{
		{"Class A", "10.0.0.0", 8, "10.0.0.0/8"},
		{"Class B", "172.16.0.0", 16, "172.16.0.0/16"},
		{"Class C", "192.168.1.0", 24, "192.168.1.0/24"},
		{"CIDR /30", "10.0.0.0", 30, "10.0.0.0/30"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			network, err := NewNetwork(1, tc.network, tc.cidr, "Test", nil)
			require.NoError(t, err)

			result := network.GetCIDRNotation()
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestNetwork_GetNetworkAddress(t *testing.T) {
	network, err := NewNetwork(1, "192.168.1.0", 24, "Test", nil)
	require.NoError(t, err)

	result := network.GetNetworkAddress()
	assert.Equal(t, "192.168.1.0", result)
}

func TestNetwork_GetBroadcastAddress(t *testing.T) {
	testCases := []struct {
		name      string
		network   string
		cidr      int
		broadcast string
	}{
		{"Class C /24", "192.168.1.0", 24, "192.168.1.255"},
		{"Class B /16", "172.16.0.0", 16, "172.16.255.255"},
		{"Class A /8", "10.0.0.0", 8, "10.255.255.255"},
		{"Small subnet /30", "192.168.1.0", 30, "192.168.1.3"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			network, err := NewNetwork(1, tc.network, tc.cidr, "Test", nil)
			require.NoError(t, err)

			result := network.GetBroadcastAddress()
			assert.Equal(t, tc.broadcast, result)
		})
	}
}

func TestNetwork_Validate_Success(t *testing.T) {
	network := &Network{
		OrganizationID: 1,
		Network:        "10.0.0.0",
		CIDR:           8,
		Description:    "Valid Network",
		Tags:           []string{"tag1"},
	}

	err := network.Validate()
	assert.NoError(t, err)
}

func TestEmptyTag(t *testing.T) {
	testCases := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "All valid tags",
			input:    []string{"tag1", "tag2", "tag3"},
			expected: []string{"tag1", "tag2", "tag3"},
		},
		{
			name:     "Mix of valid and empty",
			input:    []string{"tag1", "", "tag2", "  ", "tag3"},
			expected: []string{"tag1", "tag2", "tag3"},
		},
		{
			name:     "All empty",
			input:    []string{"", "  ", "   "},
			expected: nil,
		},
		{
			name:     "Nil input",
			input:    nil,
			expected: nil,
		},
		{
			name:     "Tags with whitespace",
			input:    []string{"  tag1  ", "tag2", "  tag3"},
			expected: []string{"tag1", "tag2", "tag3"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := emptyTag(tc.input)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestNewNetwork_CompleteValidation(t *testing.T) {
	network, err := NewNetwork(1, "192.168.0.0", 24, "Production Network", []string{"prod", "web"})

	require.NoError(t, err)
	require.NotNil(t, network)

	assert.Equal(t, 1, network.OrganizationID)
	assert.Equal(t, "192.168.0.0", network.Network)
	assert.Equal(t, 24, network.CIDR)
	assert.Equal(t, "Production Network", network.Description)
	assert.Equal(t, []string{"prod", "web"}, network.Tags)
	assert.False(t, network.CreatedAt.IsZero())
	assert.False(t, network.UpdatedAt.IsZero())

	assert.Equal(t, "192.168.0.0/24", network.GetCIDRNotation())
	assert.Equal(t, "192.168.0.0", network.GetNetworkAddress())
	assert.Equal(t, "192.168.0.255", network.GetBroadcastAddress())

	err = network.Validate()
	assert.NoError(t, err)
}
