package entity

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

	assert.Equal(t, networkID, result.NetworkID)
	assert.Equal(t, name, result.Name)
	assert.Equal(t, network, result.Network)
	assert.Equal(t, cidr, result.CIDR)
	assert.Equal(t, &vlanID, result.VlanID)
	assert.Equal(t, description, result.Description)
	assert.False(t, result.CreatedAt.IsZero())
	assert.False(t, result.UpdatedAt.IsZero())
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

	assert.Nil(t, result.VlanID)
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

	assert.Equal(t, "Production Subnet", result.Name)
	assert.Equal(t, "192.168.1.0", result.Network)
	assert.Equal(t, "Test Description", result.Description)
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
			assert.Contains(t, err.Error(), "networkid is required")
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
			assert.Contains(t, err.Error(), "network")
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
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewSubnet(1, "Test", "192.168.1.0", tc.cidr, nil, "Test")

			require.Error(t, err)
			require.Nil(t, result)
			assert.Contains(t, err.Error(), "cidr")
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
			assert.Contains(t, err.Error(), tc.expectedErr)
		})
	}
}

func TestNewSubnet_DescriptionTooLong(t *testing.T) {
	longDescription := string(make([]byte, 257))

	result, err := NewSubnet(1, "Test", "192.168.1.0", 24, nil, longDescription)

	require.Error(t, err)
	require.Nil(t, result)
	assert.Contains(t, err.Error(), "description must not exceed 256 characters")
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
			assert.Contains(t, err.Error(), "network address does not match cidr boundary")
			assert.Contains(t, err.Error(), tc.expectedNetwork)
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
			assert.Contains(t, err.Error(), "vlanid must be between 1 and 4094")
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
			assert.Equal(t, &vlanID, result.VlanID)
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

	subnet.Update(newName, newDescription, &newVlanID)

	assert.Equal(t, newName, subnet.Name)
	assert.Equal(t, newDescription, subnet.Description)
	assert.Equal(t, &newVlanID, subnet.VlanID)
	assert.Equal(t, originalCreatedAt, subnet.CreatedAt, "CreatedAt should not change")
	assert.True(t, subnet.UpdatedAt.After(originalUpdatedAt), "UpdatedAt should be updated")
}

func TestSubnet_Update_TrimWhitespace(t *testing.T) {
	subnet, _ := NewSubnet(1, "Original", "192.168.1.0", 24, nil, "Original")

	vlanID := 100
	subnet.Update("  New Name  ", "  New Description  ", &vlanID)

	assert.Equal(t, "New Name", subnet.Name)
	assert.Equal(t, "New Description", subnet.Description)
}

func TestSubnet_Update_RemoveVLAN(t *testing.T) {
	vlanID := 100
	subnet, _ := NewSubnet(1, "Test", "192.168.1.0", 24, &vlanID, "Test")

	assert.NotNil(t, subnet.VlanID)

	subnet.Update("Test", "Test", nil)

	assert.Nil(t, subnet.VlanID)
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
			assert.Equal(t, tc.expected, result)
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
			assert.Equal(t, tc.expected, result)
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
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestSubnet_GetNetworkAddress(t *testing.T) {
	subnet, err := NewSubnet(1, "Test", "192.168.1.0", 24, nil, "Test")
	require.NoError(t, err)

	result := subnet.GetNetworkAddress()
	assert.Equal(t, "192.168.1.0", result)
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
			assert.Equal(t, tc.broadcast, result)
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
			assert.Equal(t, tc.firstIP, result)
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
			assert.Equal(t, tc.lastIP, result)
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
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestSubnet_ContainsIP_InvalidIP(t *testing.T) {
	subnet, err := NewSubnet(1, "Test", "192.168.1.0", 24, nil, "Test")
	require.NoError(t, err)

	_, err = subnet.ContainsIP("invalid-ip")
	assert.Error(t, err)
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
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := subnet.IsReserved(tc.ip)
			assert.Equal(t, tc.expected, result)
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
			assert.InDelta(t, tc.expected, result, 0.01) // Allow small floating point differences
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
	assert.NoError(t, err)
}

func TestSubnet_ValidateWithinNetworkBlock_NilNetwork(t *testing.T) {
	subnet, err := NewSubnet(1, "Test", "192.168.1.0", 24, nil, "Test")
	require.NoError(t, err)

	err = subnet.ValidateWithinNetworkBlock(nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "network block is required")
}

func TestSubnet_ValidateWithinNetworkBlock_WrongNetworkID(t *testing.T) {
	networkBlock, err := NewNetwork(1, "192.168.0.0", 16, "Main network", nil)
	require.NoError(t, err)

	// Subnet with wrong NetworkID
	subnet, err := NewSubnet(999, "Test", "192.168.1.0", 24, nil, "Test")
	require.NoError(t, err)

	err = subnet.ValidateWithinNetworkBlock(networkBlock)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "does not belong to this network block")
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
			assert.Contains(t, err.Error(), "not within the parent network block boundaries")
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
			assert.NoError(t, err, "Subnet %s should be within network block", tc.name)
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
	assert.NoError(t, err)
}

func TestNewSubnet_CompleteValidation(t *testing.T) {
	vlanID := 100
	subnet, err := NewSubnet(1, "Production Subnet", "192.168.1.0", 24, &vlanID, "Production network")

	require.NoError(t, err)
	require.NotNil(t, subnet)

	assert.Equal(t, 1, subnet.NetworkID)
	assert.Equal(t, "Production Subnet", subnet.Name)
	assert.Equal(t, "192.168.1.0", subnet.Network)
	assert.Equal(t, 24, subnet.CIDR)
	assert.Equal(t, &vlanID, subnet.VlanID)
	assert.Equal(t, "Production network", subnet.Description)
	assert.False(t, subnet.CreatedAt.IsZero())
	assert.False(t, subnet.UpdatedAt.IsZero())

	// Test helper methods
	assert.Equal(t, "192.168.1.0/24", subnet.GetCIDRNotation())
	assert.Equal(t, "192.168.1.0", subnet.GetNetworkAddress())
	assert.Equal(t, "192.168.1.255", subnet.GetBroadcastAddress())
	assert.Equal(t, "192.168.1.1", subnet.GetFirstUsableIP())
	assert.Equal(t, "192.168.1.254", subnet.GetLastUsableIP())
	assert.Equal(t, 256, subnet.GetTotalIPs())
	assert.Equal(t, 254, subnet.GetUsableIPs())

	// Validate
	err = subnet.Validate()
	assert.NoError(t, err)

	// Test ContainsIP
	contains, err := subnet.ContainsIP("192.168.1.100")
	require.NoError(t, err)
	assert.True(t, contains)

	// Test IsReserved
	assert.True(t, subnet.IsReserved("192.168.1.0"))
	assert.True(t, subnet.IsReserved("192.168.1.255"))
	assert.False(t, subnet.IsReserved("192.168.1.1"))

	// Test CalculateUtilization
	utilization := subnet.CalculateUtilization(127)
	assert.InDelta(t, 50.0, utilization, 0.1)
}

func TestSubnet_EdgeCases(t *testing.T) {
	t.Run("Minimum valid name length", func(t *testing.T) {
		subnet, err := NewSubnet(1, "AB", "192.168.1.0", 24, nil, "")
		require.NoError(t, err)
		assert.Equal(t, "AB", subnet.Name)
	})

	t.Run("Maximum valid name length", func(t *testing.T) {
		name := string(make([]byte, 64))
		for i := range name {
			name = name[:i] + "A" + name[i+1:]
		}
		subnet, err := NewSubnet(1, name, "192.168.1.0", 24, nil, "")
		require.NoError(t, err)
		assert.Len(t, subnet.Name, 64)
	})

	t.Run("Maximum valid description length", func(t *testing.T) {
		desc := string(make([]byte, 256))
		for i := range desc {
			desc = desc[:i] + "A" + desc[i+1:]
		}
		subnet, err := NewSubnet(1, "Test", "192.168.1.0", 24, nil, desc)
		require.NoError(t, err)
		assert.Len(t, subnet.Description, 256)
	})

	t.Run("Empty description is valid", func(t *testing.T) {
		subnet, err := NewSubnet(1, "Test", "192.168.1.0", 24, nil, "")
		require.NoError(t, err)
		assert.Equal(t, "", subnet.Description)
	})
}
