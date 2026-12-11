package entity

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/pkg/errors"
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

	require.Equal(t, organizationID, result.OrganizationID)
	require.Equal(t, network, result.Network)
	require.Equal(t, cidr, result.CIDR)
	require.Equal(t, description, result.Description)
	require.Equal(t, tags, result.Tags)
	require.False(t, result.CreatedAt.IsZero())
	require.False(t, result.UpdatedAt.IsZero())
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

	require.Equal(t, "10.0.0.0", result.Network)
	require.Equal(t, "Test Description", result.Description)
	require.Equal(t, []string{"tag1", "tag2"}, result.Tags)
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
	require.Equal(t, []string{"valid-tag"}, result.Tags)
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
			require.Contains(t, err.Error(), "organization id is required")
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
			require.Contains(t, err.Error(), "network")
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
		{"/31 is not managed", 31},
		{"/32 is not managed", 32},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewNetwork(1, "10.0.0.0", tc.cidr, "Test", nil)

			require.Error(t, err)
			require.Nil(t, result)
			require.Contains(t, err.Error(), "cidr")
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
				require.Contains(t, err.Error(), "network address does not match CIDR boundary")
				require.Contains(t, err.Error(), tc.expectedNetwork)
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

	require.NoError(t, network.Update(newDescription, newTags))

	require.Equal(t, newDescription, network.Description)
	require.Equal(t, newTags, network.Tags)
	require.Equal(t, originalCreatedAt, network.CreatedAt, "CreatedAt should not change")
	require.True(t, network.UpdatedAt.After(originalUpdatedAt), "UpdatedAt should be updated")
}

func TestNetwork_UpdateTrimWhitespace(t *testing.T) {
	network, _ := NewNetwork(1, "10.0.0.0", 8, "Original", []string{"old"})

	require.NoError(t, network.Update("  New Description  ", []string{"  tag1  ", "", "tag2"}))

	require.Equal(t, "New Description", network.Description)
	require.Equal(t, []string{"tag1", "tag2"}, network.Tags)
}

func TestNetwork_UpdateRejectsInvalidValues(t *testing.T) {
	testCases := []struct {
		name        string
		description string
		tags        []string
		expectedErr string
	}{
		{
			name:        "Description too long",
			description: strings.Repeat("d", 257),
			tags:        []string{"tag"},
			expectedErr: "description must not exceed 256 characters",
		},
		{
			name:        "Too many tags",
			description: "Valid",
			tags:        []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11"},
			expectedErr: "must not have more than 10 tags",
		},
		{
			name:        "Tag too long",
			description: "Valid",
			tags:        []string{strings.Repeat("t", 33)},
			expectedErr: "tag must not exceed 32 characters",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			network, err := NewNetwork(1, "10.0.0.0", 8, "Valid description", []string{"tag"})
			require.NoError(t, err)

			err = network.Update(tc.description, tc.tags)

			require.Error(t, err)
			require.Contains(t, err.Error(), tc.expectedErr)
		})
	}
}

func TestNetwork_UpdateAcceptsBoundaryValues(t *testing.T) {
	network, err := NewNetwork(1, "10.0.0.0", 8, "Valid description", []string{"tag"})
	require.NoError(t, err)

	tags := make([]string, 10)
	for i := range tags {
		tags[i] = strings.Repeat("t", 32)
	}

	require.NoError(t, network.Update(strings.Repeat("d", 256), tags))
	require.Len(t, network.Description, 256)
	require.Len(t, network.Tags, 10)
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
			require.Equal(t, tc.expected, result)
		})
	}
}

func TestNetwork_GetNetworkAddress(t *testing.T) {
	network, err := NewNetwork(1, "192.168.1.0", 24, "Test", nil)
	require.NoError(t, err)

	result := network.GetNetworkAddress()
	require.Equal(t, "192.168.1.0", result)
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
			require.Equal(t, tc.broadcast, result)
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
	require.NoError(t, err)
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
			expected: []string{},
		},
		{
			name:     "Nil input",
			input:    nil,
			expected: []string{},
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
			require.NotNil(t, result)
			require.Equal(t, tc.expected, result)
		})
	}
}

func TestNewNetwork_CompleteValidation(t *testing.T) {
	network, err := NewNetwork(1, "192.168.0.0", 24, "Production Network", []string{"prod", "web"})

	require.NoError(t, err)
	require.NotNil(t, network)

	require.Equal(t, 1, network.OrganizationID)
	require.Equal(t, "192.168.0.0", network.Network)
	require.Equal(t, 24, network.CIDR)
	require.Equal(t, "Production Network", network.Description)
	require.Equal(t, []string{"prod", "web"}, network.Tags)
	require.False(t, network.CreatedAt.IsZero())
	require.False(t, network.UpdatedAt.IsZero())

	require.Equal(t, "192.168.0.0/24", network.GetCIDRNotation())
	require.Equal(t, "192.168.0.0", network.GetNetworkAddress())
	require.Equal(t, "192.168.0.255", network.GetBroadcastAddress())

	err = network.Validate()
	require.NoError(t, err)
}

func TestNetwork_ValidateNoOverlap(t *testing.T) {
	// The organization already holds 10.0.0.0/8.
	existing := []*Network{
		{ID: 3, OrganizationID: 1, Network: "10.0.0.0", CIDR: 8},
	}

	testCases := []struct {
		name     string
		network  string
		cidr     int
		overlaps bool
	}{
		{"identical range", "10.0.0.0", 8, true},
		{"contained in the existing one", "10.1.0.0", 16, true},
		{"last address of the existing one", "10.255.255.255", 32, true},
		{"adjacent below", "9.0.0.0", 8, false},
		{"adjacent above", "11.0.0.0", 8, false},
		{"different private range", "192.168.0.0", 16, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			network := &Network{OrganizationID: 1, Network: tc.network, CIDR: tc.cidr}

			err := network.ValidateNoOverlap(existing)

			if !tc.overlaps {
				require.NoError(t, err)
				return
			}

			require.Error(t, err)

			coreRuleErr := &errors.CoreRuleError{}
			require.ErrorAs(t, err, &coreRuleErr)
			require.Equal(t, "network_overlap", coreRuleErr.Rule)
			require.Contains(t, err.Error(), "10.0.0.0/8", "the message must name the existing block")
		})
	}
}

func TestNetwork_ValidateNoOverlap_EmptyAndNil(t *testing.T) {
	network := &Network{OrganizationID: 1, Network: "10.0.0.0", CIDR: 8}

	require.NoError(t, network.ValidateNoOverlap(nil))
	require.NoError(t, network.ValidateNoOverlap([]*Network{}))
	require.NoError(t, network.ValidateNoOverlap([]*Network{nil}))
}

func TestNetwork_ValidateNoOverlap_SkipsItself(t *testing.T) {
	network := &Network{ID: 4, OrganizationID: 1, Network: "10.0.0.0", CIDR: 8}

	require.NoError(t, network.ValidateNoOverlap([]*Network{network}))
}
