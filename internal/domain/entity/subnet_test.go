package entity

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestNewSubnet_Success(t *testing.T) {
	networkID := 1
	name := "Production Subnet"
	network := "192.168.1.0"
	cidr := 24
	vlanID := 100
	description := "Production network subnet"

	result, err := NewSubnet(networkID, name, network, cidr, &vlanID, description)

	require.NoError(t, err)
	require.NotNil(t, result)

	require.Equal(t, networkID, result.NetworkID)
	require.Equal(t, name, result.Name)
	require.Equal(t, network, result.Network)
	require.Equal(t, cidr, result.CIDR)
	require.Equal(t, &vlanID, result.VlanID)
	require.Equal(t, description, result.Description)
	require.False(t, result.CreatedAt.IsZero())
	require.False(t, result.UpdatedAt.IsZero())
}

func TestNewSubnet_WithoutVLAN(t *testing.T) {
	networkID := 1
	name := "Test Subnet"
	network := "10.0.1.0"
	cidr := 24
	description := "Test subnet without VLAN"

	result, err := NewSubnet(networkID, name, network, cidr, nil, description)

	require.NoError(t, err)
	require.NotNil(t, result)

	require.Nil(t, result.VlanID)
}

func TestNewSubnet_TrimWhitespace(t *testing.T) {
	networkID := 1
	name := "  Production Subnet  "
	network := "  192.168.1.0  "
	cidr := 24
	vlanID := 100
	description := "  Test Description  "

	result, err := NewSubnet(networkID, name, network, cidr, &vlanID, description)

	require.NoError(t, err)
	require.NotNil(t, result)

	require.Equal(t, "Production Subnet", result.Name)
	require.Equal(t, "192.168.1.0", result.Network)
	require.Equal(t, "Test Description", result.Description)
}

func TestNewSubnet_InvalidNetworkID(t *testing.T) {
	testCases := []struct {
		name      string
		networkID int
	}{
		{"Zero network ID", 0},
		{"Negative network ID", -1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewSubnet(tc.networkID, "Test", "192.168.1.0", 24, nil, "Test")

			require.Error(t, err)
			require.Nil(t, result)
			require.Contains(t, err.Error(), "network block is required")
		})
	}
}

func TestNewSubnet_InvalidIPAddress(t *testing.T) {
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
			result, err := NewSubnet(1, "Test", tc.network, 24, nil, "Test")

			require.Error(t, err)
			require.Nil(t, result)
			require.Contains(t, err.Error(), "network")
		})
	}
}

func TestNewSubnet_InvalidCIDR(t *testing.T) {
	testCases := []struct {
		name string
		cidr int
	}{
		{"Negative CIDR", -1},
		{"CIDR too large", 33},
		{"Zero CIDR", 0},
		{"CIDR shoter than /8", 7},
		{"/31 is not managed", 31},
		{"/32 is not managed", 32},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewSubnet(1, "Test", "192.168.1.0", tc.cidr, nil, "Test")

			require.Error(t, err)
			require.Nil(t, result)
			require.Contains(t, err.Error(), "cidr")
		})
	}
}

func TestNewSubnet_InvalidName(t *testing.T) {
	testCases := []struct {
		name        string
		subnetName  string
		expectedErr string
	}{
		{"Empty name", "", "name is required"},
		{"Name too short", "A", "at least 2 characters"},
		{"Name too long", string(make([]byte, 65)), "must not exceed 64 characters"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewSubnet(1, tc.subnetName, "192.168.1.0", 24, nil, "Test")

			require.Error(t, err)
			require.Nil(t, result)
			require.Contains(t, err.Error(), tc.expectedErr)
		})
	}
}

func TestNewSubnet_DescriptionTooLong(t *testing.T) {
	longDescription := string(make([]byte, 257))

	result, err := NewSubnet(1, "Test", "192.168.1.0", 24, nil, longDescription)

	require.Error(t, err)
	require.Nil(t, result)
	require.Contains(t, err.Error(), "description must not exceed 256 characters")
}

func TestNewSubnet_NetworkNotAlignedToCIDR(t *testing.T) {
	testCases := []struct {
		name            string
		network         string
		cidr            int
		expectedNetwork string
	}{
		{
			name:            "Host IP instead of network /24",
			network:         "192.168.1.5",
			cidr:            24,
			expectedNetwork: "192.168.1.0",
		},
		{
			name:            "Host IP instead of network /30",
			network:         "10.0.0.2",
			cidr:            30,
			expectedNetwork: "10.0.0.0",
		},
		{
			name:            "Misaligned /25 network",
			network:         "192.168.1.200",
			cidr:            25,
			expectedNetwork: "192.168.1.128",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewSubnet(1, "Test", tc.network, tc.cidr, nil, "Test")

			require.Error(t, err)
			require.Nil(t, result)
			require.Contains(t, err.Error(), "network address does not match cidr boundary")
			require.Contains(t, err.Error(), tc.expectedNetwork)
		})
	}
}

func TestNewSubnet_InvalidVLAN(t *testing.T) {
	testCases := []struct {
		name   string
		vlanID int
	}{
		{"VLAN too low", 0},
		{"VLAN too high", 4095},
		{"Negative VLAN", -1},
		{"VLAN far too high", 10000},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			vlanID := tc.vlanID
			result, err := NewSubnet(1, "Test", "192.168.1.0", 24, &vlanID, "Test")

			require.Error(t, err)
			require.Nil(t, result)
			require.Contains(t, err.Error(), "vlan id must be between 1 and 4094")
		})
	}
}

func TestNewSubnet_ValidVLANRange(t *testing.T) {
	testCases := []struct {
		name   string
		vlanID int
	}{
		{"VLAN 1", 1},
		{"VLAN 100", 100},
		{"VLAN 2000", 2000},
		{"VLAN 4094", 4094},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			vlanID := tc.vlanID
			result, err := NewSubnet(1, "Test", "192.168.1.0", 24, &vlanID, "Test")

			require.NoError(t, err)
			require.NotNil(t, result)
			require.Equal(t, &vlanID, result.VlanID)
		})
	}
}

func TestSubnet_Update(t *testing.T) {
	vlanID := 100
	subnet, _ := NewSubnet(1, "Original Name", "192.168.1.0", 24, &vlanID, "Original Description")
	originalCreatedAt := subnet.CreatedAt
	originalUpdatedAt := subnet.UpdatedAt

	// Wait a bit to ensure UpdatedAt changes
	time.Sleep(10 * time.Millisecond)

	newName := "Updated Name"
	newDescription := "Updated Description"
	newVlanID := 200

	require.NoError(t, subnet.Update(newName, newDescription, &newVlanID))

	require.Equal(t, newName, subnet.Name)
	require.Equal(t, newDescription, subnet.Description)
	require.Equal(t, &newVlanID, subnet.VlanID)
	require.Equal(t, originalCreatedAt, subnet.CreatedAt, "CreatedAt should not change")
	require.True(t, subnet.UpdatedAt.After(originalUpdatedAt), "UpdatedAt should be updated")
}

func TestSubnet_UpdateTrimWhitespace(t *testing.T) {
	subnet, _ := NewSubnet(1, "Original", "192.168.1.0", 24, nil, "Original")

	vlanID := 100
	require.NoError(t, subnet.Update("  New Name  ", "  New Description  ", &vlanID))

	require.Equal(t, "New Name", subnet.Name)
	require.Equal(t, "New Description", subnet.Description)
}

func TestSubnet_UpdateRemoveVLAN(t *testing.T) {
	vlanID := 100
	subnet, _ := NewSubnet(1, "Test", "192.168.1.0", 24, &vlanID, "Test")

	require.NotNil(t, subnet.VlanID)

	require.NoError(t, subnet.Update("Test", "Test", nil))

	require.Nil(t, subnet.VlanID)
}

func TestSubnet_UpdateRejectsInvalidValues(t *testing.T) {
	vlanTooLow := 0
	vlanTooHigh := 4095

	testCases := []struct {
		name        string
		subnetName  string
		description string
		vlanID      *int
		expectedErr string
	}{
		{"Empty name", "", "Test", nil, "name is required"},
		{"Name too short", "A", "Test", nil, "at least 2 characters"},
		{"Name too long", strings.Repeat("a", 65), "Test", nil, "must not exceed 64 characters"},
		{"Description too long", "Test", strings.Repeat("d", 257), nil, "description must not exceed 256 characters"},
		{"VLAN too low", "Test", "Test", &vlanTooLow, "vlan id must be between 1 and 4094"},
		{"VLAN too high", "Test", "Test", &vlanTooHigh, "vlan id must be between 1 and 4094"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			vlanID := 100
			subnet, err := NewSubnet(1, "Valid Name", "192.168.1.0", 24, &vlanID, "Valid description")
			require.NoError(t, err)

			err = subnet.Update(tc.subnetName, tc.description, tc.vlanID)

			require.Error(t, err)
			require.Contains(t, err.Error(), tc.expectedErr)
		})
	}
}

func TestSubnet_GetCIDRNotation(t *testing.T) {
	testCases := []struct {
		name     string
		network  string
		cidr     int
		expected string
	}{
		{"Class C /24", "192.168.1.0", 24, "192.168.1.0/24"},
		{"Small subnet /30", "10.0.0.0", 30, "10.0.0.0/30"},
		{"Large subnet /16", "172.16.0.0", 16, "172.16.0.0/16"},
		{"Very small /29", "192.168.1.0", 29, "192.168.1.0/29"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			subnet, err := NewSubnet(1, "Test", tc.network, tc.cidr, nil, "Test")
			require.NoError(t, err)

			result := subnet.GetCIDRNotation()
			require.Equal(t, tc.expected, result)
		})
	}
}

func TestSubnet_GetTotalIPs(t *testing.T) {
	testCases := []struct {
		name     string
		network  string
		cidr     int
		expected int
	}{
		{"CIDR /30 (4 IPs)", "192.168.1.0", 30, 4},
		{"CIDR /29 (8 IPs)", "192.168.1.0", 29, 8},
		{"CIDR /28 (16 IPs)", "192.168.1.0", 28, 16},
		{"CIDR /27 (32 IPs)", "192.168.1.0", 27, 32},
		{"CIDR /26 (64 IPs)", "192.168.1.0", 26, 64},
		{"CIDR /25 (128 IPs)", "192.168.1.0", 25, 128},
		{"CIDR /24 (256 IPs)", "192.168.1.0", 24, 256},
		{"CIDR /16 (65536 IPs)", "192.168.0.0", 16, 65536}, // Corrigido para 192.168.0.0
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			subnet, err := NewSubnet(1, "Test", tc.network, tc.cidr, nil, "Test")
			require.NoError(t, err)

			result := subnet.GetTotalIPs()
			require.Equal(t, tc.expected, result)
		})
	}
}

func TestSubnet_GetUsableIPs(t *testing.T) {
	testCases := []struct {
		name     string
		cidr     int
		expected int
	}{
		{"CIDR /30 (2 usable)", 30, 2},
		{"CIDR /29 (6 usable)", 29, 6},
		{"CIDR /28 (14 usable)", 28, 14},
		{"CIDR /27 (30 usable)", 27, 30},
		{"CIDR /26 (62 usable)", 26, 62},
		{"CIDR /25 (126 usable)", 25, 126},
		{"CIDR /24 (254 usable)", 24, 254},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			subnet, err := NewSubnet(1, "Test", "192.168.1.0", tc.cidr, nil, "Test")
			require.NoError(t, err)

			result := subnet.GetUsableIPs()
			require.Equal(t, tc.expected, result)
		})
	}
}

func TestSubnet_GetNetworkAddress(t *testing.T) {
	subnet, err := NewSubnet(1, "Test", "192.168.1.0", 24, nil, "Test")
	require.NoError(t, err)

	result := subnet.GetNetworkAddress()
	require.Equal(t, "192.168.1.0", result)
}

func TestSubnet_GetBroadcastAddress(t *testing.T) {
	testCases := []struct {
		name      string
		network   string
		cidr      int
		broadcast string
	}{
		{"Class C /24", "192.168.1.0", 24, "192.168.1.255"},
		{"Small subnet /30", "192.168.1.0", 30, "192.168.1.3"},
		{"Subnet /29", "10.0.0.0", 29, "10.0.0.7"},
		{"Subnet /28", "172.16.0.0", 28, "172.16.0.15"},
		{"Subnet /27", "192.168.0.0", 27, "192.168.0.31"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			subnet, err := NewSubnet(1, "Test", tc.network, tc.cidr, nil, "Test")
			require.NoError(t, err)

			result := subnet.GetBroadcastAddress()
			require.Equal(t, tc.broadcast, result)
		})
	}
}

func TestSubnet_GetFirstUsableIP(t *testing.T) {
	testCases := []struct {
		name    string
		network string
		cidr    int
		firstIP string
	}{
		{"Class C /24", "192.168.1.0", 24, "192.168.1.1"},
		{"Small subnet /30", "192.168.1.0", 30, "192.168.1.1"},
		{"Subnet /29", "10.0.0.0", 29, "10.0.0.1"},
		{"Subnet /27", "172.16.0.0", 27, "172.16.0.1"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			subnet, err := NewSubnet(1, "Test", tc.network, tc.cidr, nil, "Test")
			require.NoError(t, err)

			result := subnet.GetFirstUsableIP()
			require.Equal(t, tc.firstIP, result)
		})
	}
}

func TestSubnet_GetLastUsableIP(t *testing.T) {
	testCases := []struct {
		name    string
		network string
		cidr    int
		lastIP  string
	}{
		{"Class C /24", "192.168.1.0", 24, "192.168.1.254"},
		{"Small subnet /30", "192.168.1.0", 30, "192.168.1.2"},
		{"Subnet /29", "10.0.0.0", 29, "10.0.0.6"},
		{"Subnet /28", "172.16.0.0", 28, "172.16.0.14"},
		{"Subnet /27", "192.168.0.0", 27, "192.168.0.30"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			subnet, err := NewSubnet(1, "Test", tc.network, tc.cidr, nil, "Test")
			require.NoError(t, err)

			result := subnet.GetLastUsableIP()
			require.Equal(t, tc.lastIP, result)
		})
	}
}

func TestSubnet_ContainsIP(t *testing.T) {
	subnet, err := NewSubnet(1, "Test", "192.168.1.0", 24, nil, "Test")
	require.NoError(t, err)

	testCases := []struct {
		name     string
		ip       string
		expected bool
	}{
		{"IP in range - first usable", "192.168.1.1", true},
		{"IP in range - last usable", "192.168.1.254", true},
		{"IP in range - middle", "192.168.1.100", true},
		{"Network address", "192.168.1.0", true},
		{"Broadcast address", "192.168.1.255", true},
		{"IP out of range - lower", "192.168.0.255", false},
		{"IP out of range - higher", "192.168.2.0", false},
		{"Completely different network", "10.0.0.1", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := subnet.ContainsIP(tc.ip)
			require.NoError(t, err)
			require.Equal(t, tc.expected, result)
		})
	}
}

func TestSubnet_ContainsIP_InvalidIP(t *testing.T) {
	subnet, err := NewSubnet(1, "Test", "192.168.1.0", 24, nil, "Test")
	require.NoError(t, err)

	_, err = subnet.ContainsIP("invalid-ip")
	require.Error(t, err)
}

func TestSubnet_IsReserved(t *testing.T) {
	subnet, err := NewSubnet(1, "Test", "192.168.1.0", 24, nil, "Test")
	require.NoError(t, err)

	testCases := []struct {
		name     string
		ip       string
		expected bool
	}{
		{"Network address is reserved", "192.168.1.0", true},
		{"Broadcast address is reserved", "192.168.1.255", true},
		{"First usable IP not reserved", "192.168.1.1", false},
		{"Last usable IP not reserved", "192.168.1.254", false},
		{"Middle IP not reserved", "192.168.1.100", false},
		{"Invalid address is not reported as reserved", "not-an-ip", false},
		{"Mapped form of the network address is not a valid IPv4", "::ffff:192.168.1.0", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := subnet.IsReserved(tc.ip)
			require.Equal(t, tc.expected, result)
		})
	}
}

func TestSubnet_CalculateUtilization(t *testing.T) {
	subnet, err := NewSubnet(1, "Test", "192.168.1.0", 24, nil, "Test")
	require.NoError(t, err)

	testCases := []struct {
		name        string
		allocatedIP int
		expected    float64
	}{
		{"0% utilization", 0, 0.0},
		{"~1% utilization", 1, 0.39370078740157}, // 1/254
		{"~50% utilization", 127, 50.0},
		{"100% utilization", 254, 100.0},
		{"Over 100% (edge case)", 300, 118.11023622047244}, // Should handle gracefully
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := subnet.CalculateUtilization(tc.allocatedIP)
			require.InDelta(t, tc.expected, result, 0.01) // Allow small floating point differences
		})
	}
}

func TestSubnet_ValidateWithinNetworkBlock_Success(t *testing.T) {
	// Network block: 192.168.0.0/16
	networkBlock, err := NewNetwork(1, "192.168.0.0", 16, "Main network", nil)
	require.NoError(t, err)

	// Subnet: 192.168.1.0/24 (within 192.168.0.0/16)
	subnet, err := NewSubnet(1, "Test", "192.168.1.0", 24, nil, "Test")
	require.NoError(t, err)

	// Set subnet's NetworkID to match the network block
	subnet.NetworkID = networkBlock.ID

	err = subnet.ValidateWithinNetworkBlock(networkBlock)
	require.NoError(t, err)
}

func TestSubnet_ValidateWithinNetworkBlock_SameSizeAsBloc(t *testing.T) {
	networkBlock, err := NewNetwork(1, "192.168.1.0", 24, "Home network", nil)
	require.NoError(t, err)
	networkBlock.ID = 1

	subnet, err := NewSubnet(networkBlock.ID, "LAN", "192.168.1.0", 24, nil, "")
	require.NoError(t, err)

	require.NoError(t, subnet.ValidateWithinNetworkBlock(networkBlock))
}

func TestSubnet_ValidateWithinNetworkBlock_ShorterThanBlock(t *testing.T) {
	networkBlock, err := NewNetwork(1, "192.168.1.0", 24, "Home network", nil)
	require.NoError(t, err)
	networkBlock.ID = 1

	subnet, err := NewSubnet(networkBlock.ID, "Too large", "192.168.0.0", 23, nil, "")
	require.NoError(t, err)

	err = subnet.ValidateWithinNetworkBlock(networkBlock)

	validationErr := &errors.ValidationError{}
	require.ErrorAs(t, err, &validationErr)
	require.Contains(t, err.Error(), "must not be shorter than network block CIDR /24")
}

func TestSubnet_ValidateWithinNetworkBlock_NilNetwork(t *testing.T) {
	subnet, err := NewSubnet(1, "Test", "192.168.1.0", 24, nil, "Test")
	require.NoError(t, err)

	err = subnet.ValidateWithinNetworkBlock(nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "network block is required")
}

func TestSubnet_ValidateWithinNetworkBlock_WrongNetworkID(t *testing.T) {
	networkBlock, err := NewNetwork(1, "192.168.0.0", 16, "Main network", nil)
	require.NoError(t, err)

	// Subnet with wrong NetworkID
	subnet, err := NewSubnet(999, "Test", "192.168.1.0", 24, nil, "Test")
	require.NoError(t, err)

	err = subnet.ValidateWithinNetworkBlock(networkBlock)
	require.Error(t, err)
	require.Contains(t, err.Error(), "does not belong to this network block")
}

func TestSubnet_ValidateWithinNetworkBlock_OutsideBoundaries(t *testing.T) {
	// Network block: 192.168.0.0/16
	networkBlock, err := NewNetwork(1, "192.168.0.0", 16, "Main network", nil)
	require.NoError(t, err)

	testCases := []struct {
		name    string
		network string
		cidr    int
	}{
		{"Completely outside - 10.x", "10.0.1.0", 24},
		{"Completely outside - 172.x", "172.16.1.0", 24},
		{"Partially overlapping", "192.169.0.0", 24}, // Outside 192.168.0.0/16
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			subnet, err := NewSubnet(1, "Test", tc.network, tc.cidr, nil, "Test")
			require.NoError(t, err)

			// Set subnet's NetworkID to match the network block
			subnet.NetworkID = networkBlock.ID

			err = subnet.ValidateWithinNetworkBlock(networkBlock)
			require.Error(t, err)
			require.Contains(t, err.Error(), "not within the parent network block boundaries")
		})
	}
}

func TestSubnet_ValidateWithinNetworkBlock_MultipleSubnets(t *testing.T) {
	// Network block: 10.0.0.0/8
	networkBlock, err := NewNetwork(1, "10.0.0.0", 8, "Large network", nil)
	require.NoError(t, err)

	validSubnets := []struct {
		name    string
		network string
		cidr    int
	}{
		{"Subnet 1", "10.0.1.0", 24},
		{"Subnet 2", "10.1.0.0", 16},
		{"Subnet 3", "10.255.255.0", 24},
		{"Small subnet", "10.10.10.0", 30},
	}

	for _, tc := range validSubnets {
		t.Run(tc.name, func(t *testing.T) {
			subnet, err := NewSubnet(1, tc.name, tc.network, tc.cidr, nil, "Test")
			require.NoError(t, err)

			// Set subnet's NetworkID to match the network block
			subnet.NetworkID = networkBlock.ID

			err = subnet.ValidateWithinNetworkBlock(networkBlock)
			require.NoError(t, err, "Subnet %s should be within network block", tc.name)
		})
	}
}

func TestSubnet_Validate_Success(t *testing.T) {
	vlanID := 100
	subnet := &Subnet{
		NetworkID:   1,
		Name:        "Test Subnet",
		Network:     "192.168.1.0",
		CIDR:        24,
		VlanID:      &vlanID,
		Description: "Valid subnet",
	}

	err := subnet.Validate()
	require.NoError(t, err)
}

func TestNewSubnet_CompleteValidation(t *testing.T) {
	vlanID := 100
	subnet, err := NewSubnet(1, "Production Subnet", "192.168.1.0", 24, &vlanID, "Production network")

	require.NoError(t, err)
	require.NotNil(t, subnet)

	require.Equal(t, 1, subnet.NetworkID)
	require.Equal(t, "Production Subnet", subnet.Name)
	require.Equal(t, "192.168.1.0", subnet.Network)
	require.Equal(t, 24, subnet.CIDR)
	require.Equal(t, &vlanID, subnet.VlanID)
	require.Equal(t, "Production network", subnet.Description)
	require.False(t, subnet.CreatedAt.IsZero())
	require.False(t, subnet.UpdatedAt.IsZero())

	// Test helper methods
	require.Equal(t, "192.168.1.0/24", subnet.GetCIDRNotation())
	require.Equal(t, "192.168.1.0", subnet.GetNetworkAddress())
	require.Equal(t, "192.168.1.255", subnet.GetBroadcastAddress())
	require.Equal(t, "192.168.1.1", subnet.GetFirstUsableIP())
	require.Equal(t, "192.168.1.254", subnet.GetLastUsableIP())
	require.Equal(t, 256, subnet.GetTotalIPs())
	require.Equal(t, 254, subnet.GetUsableIPs())

	// Validate
	err = subnet.Validate()
	require.NoError(t, err)

	// Test ContainsIP
	contains, err := subnet.ContainsIP("192.168.1.100")
	require.NoError(t, err)
	require.True(t, contains)

	// Test IsReserved
	require.True(t, subnet.IsReserved("192.168.1.0"))
	require.True(t, subnet.IsReserved("192.168.1.255"))
	require.False(t, subnet.IsReserved("192.168.1.1"))

	// Test CalculateUtilization
	utilization := subnet.CalculateUtilization(127)
	require.InDelta(t, 50.0, utilization, 0.1)
}

func TestSubnet_EdgeCases(t *testing.T) {
	t.Run("Minimum valid name length", func(t *testing.T) {
		subnet, err := NewSubnet(1, "AB", "192.168.1.0", 24, nil, "")
		require.NoError(t, err)
		require.Equal(t, "AB", subnet.Name)
	})

	t.Run("Maximum valid name length", func(t *testing.T) {
		name := string(make([]byte, 64))
		for i := range name {
			name = name[:i] + "A" + name[i+1:]
		}
		subnet, err := NewSubnet(1, name, "192.168.1.0", 24, nil, "")
		require.NoError(t, err)
		require.Len(t, subnet.Name, 64)
	})

	t.Run("Maximum valid description length", func(t *testing.T) {
		desc := string(make([]byte, 256))
		for i := range desc {
			desc = desc[:i] + "A" + desc[i+1:]
		}
		subnet, err := NewSubnet(1, "Test", "192.168.1.0", 24, nil, desc)
		require.NoError(t, err)
		require.Len(t, subnet.Description, 256)
	})

	t.Run("Empty description is valid", func(t *testing.T) {
		subnet, err := NewSubnet(1, "Test", "192.168.1.0", 24, nil, "")
		require.NoError(t, err)
		require.Empty(t, subnet.Description)
	})
}

func TestSubnet_ValidateNoOverlap(t *testing.T) {
	// The block already holds 10.0.1.0/24.
	existing := []*Subnet{
		{ID: 7, NetworkID: 1, Name: "Existing", Network: "10.0.1.0", CIDR: 24},
	}

	testCases := []struct {
		name      string
		network   string
		cidr      int
		overlaps  bool
		reasoning string
	}{
		{"identical range", "10.0.1.0", 24, true, "same block twice"},
		{"contained in the existing one", "10.0.1.128", 25, true, "a /25 inside the /24"},
		{"contains the existing one", "10.0.0.0", 23, true, "a /23 swallowing the /24"},
		{"same address, longer prefix", "10.0.1.0", 25, true, "shares the lower half"},
		{"adjacent below", "10.0.0.0", 24, false, "ends right before it starts"},
		{"adjacent above", "10.0.2.0", 24, false, "starts right after it ends"},
		{"far away", "10.0.9.0", 24, false, "no shared address"},
		{"single address inside", "10.0.1.50", 32, true, "one address of the /24"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			subnet := &Subnet{NetworkID: 1, Name: "New", Network: tc.network, CIDR: tc.cidr}

			err := subnet.ValidateNoOverlap(existing)

			if !tc.overlaps {
				require.NoError(t, err, tc.reasoning)
				return
			}

			require.Error(t, err, tc.reasoning)

			coreRuleErr := &errors.CoreRuleError{}
			require.ErrorAs(t, err, &coreRuleErr)
			require.Equal(t, "subnet_overlap", coreRuleErr.Rule)
			require.Contains(t, err.Error(), "10.0.1.0/24", "the message must name the existing subnet")
		})
	}
}

func TestSubnet_ValidateNoOverlap_EmptyAndNil(t *testing.T) {
	subnet := &Subnet{NetworkID: 1, Name: "Only", Network: "10.0.1.0", CIDR: 24}

	require.NoError(t, subnet.ValidateNoOverlap(nil))
	require.NoError(t, subnet.ValidateNoOverlap([]*Subnet{}))
	require.NoError(t, subnet.ValidateNoOverlap([]*Subnet{nil}))
}

func TestSubnet_ValidateNoOverlap_SkipsItself(t *testing.T) {
	subnet := &Subnet{ID: 5, NetworkID: 1, Name: "Self", Network: "10.0.1.0", CIDR: 24}

	// A persisted subnet always overlaps itself, which must not be reported.
	require.NoError(t, subnet.ValidateNoOverlap([]*Subnet{subnet}))
}

func TestSubnet_ValidateNoOverlap_FindsOverlapBeyondTheFirstEntry(t *testing.T) {
	existing := []*Subnet{
		{ID: 1, NetworkID: 1, Name: "A", Network: "10.0.1.0", CIDR: 24},
		{ID: 2, NetworkID: 1, Name: "B", Network: "10.0.2.0", CIDR: 24},
		{ID: 3, NetworkID: 1, Name: "C", Network: "10.0.3.0", CIDR: 24},
	}

	subnet := &Subnet{NetworkID: 1, Name: "New", Network: "10.0.3.64", CIDR: 26}

	err := subnet.ValidateNoOverlap(existing)

	require.Error(t, err)
	require.Contains(t, err.Error(), "10.0.3.0/24")
}
