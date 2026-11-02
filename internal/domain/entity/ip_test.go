package entity

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestAllocationStatus_IsValid tests the AllocationStatus.IsValid method.
func TestAllocationStatus_IsValid(t *testing.T) {
	tests := []struct {
		name   string
		status AllocationStatus
		want   bool
	}{
		{
			name:   "assigned status is valid",
			status: StatusAssigned,
			want:   true,
		},
		{
			name:   "reserved status is valid",
			status: StatusReserved,
			want:   true,
		},
		{
			name:   "empty status is invalid",
			status: "",
			want:   false,
		},
		{
			name:   "unknown status is invalid",
			status: "unknown",
			want:   false,
		},
		{
			name:   "available status is invalid",
			status: "available",
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.status.IsValid()
			require.Equal(t, tt.want, got)
		})
	}
}

// TestNewIP_Success tests successful IP allocation creation.
func TestNewIP_Success(t *testing.T) {
	tests := []struct {
		name       string
		subnetID   int
		ipAddress  string
		macAddress string
		status     AllocationStatus
		hostname   string
		note       string
	}{
		{
			name:       "valid assigned IP",
			subnetID:   1,
			ipAddress:  "192.168.1.10",
			macAddress: "00:11:22:33:44:55",
			status:     StatusAssigned,
			hostname:   "server01",
			note:       "Production server",
		},
		{
			name:       "valid reserved IP",
			subnetID:   1,
			ipAddress:  "192.168.1.20",
			macAddress: "",
			status:     StatusReserved,
			hostname:   "gateway",
			note:       "Reserved for gateway",
		},
		{
			name:       "minimal valid IP",
			subnetID:   1,
			ipAddress:  "10.0.0.1",
			macAddress: "",
			status:     StatusAssigned,
			hostname:   "h",
			note:       "",
		},
		{
			name:       "with long hostname",
			subnetID:   1,
			ipAddress:  "10.0.0.2",
			macAddress: "AA:BB:CC:DD:EE:FF",
			status:     StatusAssigned,
			hostname:   "this-is-a-very-long-hostname",
			note:       "Test note",
		},
		{
			name:       "with long note",
			subnetID:   1,
			ipAddress:  "10.0.0.3",
			macAddress: "11:22:33:44:55:66",
			status:     StatusReserved,
			hostname:   "device01",
			note:       "This is a very long note that contains detailed information about the allocation purpose and configuration details",
		},
		{
			name:       "valid IP between spaces",
			subnetID:   1,
			ipAddress:  "10.0.0.4    ",
			macAddress: "11:22:33:44:55:66",
			status:     StatusReserved,
			hostname:   "device02",
			note:       "Simple Note!",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip, err := NewIP(tt.subnetID, tt.ipAddress, tt.macAddress, tt.status, tt.hostname, tt.note)

			require.NoError(t, err)
			require.NotNil(t, ip)
			require.Equal(t, tt.subnetID, ip.SubnetID)
			require.Equal(t, strings.TrimSpace(tt.ipAddress), ip.IPAddress)
			require.Equal(t, tt.macAddress, ip.MACAddress)
			require.Equal(t, tt.status, ip.Status)
			require.Equal(t, tt.hostname, ip.Hostname)
			require.Equal(t, tt.note, ip.Note)
			require.False(t, ip.CreatedAt.IsZero())
			require.False(t, ip.UpdatedAt.IsZero())
		})
	}
}

// TestNewIP_ValidationErrors tests NewIP validation failures.
func TestNewIP_ValidationErrors(t *testing.T) {
	tests := []struct {
		name        string
		subnetID    int
		ipAddress   string
		macAddress  string
		status      AllocationStatus
		hostname    string
		note        string
		expectedErr string
	}{
		{
			name:        "zero subnet ID",
			subnetID:    0,
			ipAddress:   "192.168.1.10",
			macAddress:  "00:11:22:33:44:55",
			status:      StatusAssigned,
			hostname:    "server01",
			note:        "",
			expectedErr: "subnet ID is required",
		},
		{
			name:        "negative subnet ID",
			subnetID:    -1,
			ipAddress:   "192.168.1.10",
			macAddress:  "00:11:22:33:44:55",
			status:      StatusAssigned,
			hostname:    "server01",
			note:        "",
			expectedErr: "subnet ID is required",
		},
		{
			name:        "empty hostname",
			subnetID:    1,
			ipAddress:   "192.168.1.10",
			macAddress:  "00:11:22:33:44:55",
			status:      StatusAssigned,
			hostname:    "",
			note:        "",
			expectedErr: "hostname required",
		},
		{
			name:        "hostname too long (33 chars)",
			subnetID:    1,
			ipAddress:   "192.168.1.10",
			macAddress:  "00:11:22:33:44:55",
			status:      StatusAssigned,
			hostname:    "this-hostname-is-way-too-long-33c",
			note:        "",
			expectedErr: "hostname must not exceed 32 characters",
		},
		{
			name:        "mac address too long (18 chars)",
			subnetID:    1,
			ipAddress:   "192.168.1.10",
			macAddress:  "00:11:22:33:44:55:66",
			status:      StatusAssigned,
			hostname:    "server01",
			note:        "",
			expectedErr: "mac address must not exceed 17 characters",
		},
		{
			name:        "note too long (129 chars)",
			subnetID:    1,
			ipAddress:   "192.168.1.10",
			macAddress:  "00:11:22:33:44:55",
			status:      StatusAssigned,
			hostname:    "server01",
			note:        "This is an extremely long note that exceeds the maximum allowed length of 128 characters and should trigger a validation error when creating",
			expectedErr: "note must not exceed 128 characters",
		},
		{
			name:        "invalid status",
			subnetID:    1,
			ipAddress:   "192.168.1.10",
			macAddress:  "00:11:22:33:44:55",
			status:      "invalid",
			hostname:    "server01",
			note:        "",
			expectedErr: "status must be 'assigned' or 'reserved'",
		},
		{
			name:        "empty status",
			subnetID:    1,
			ipAddress:   "192.168.1.10",
			macAddress:  "00:11:22:33:44:55",
			status:      "",
			hostname:    "server01",
			note:        "",
			expectedErr: "status must be 'assigned' or 'reserved'",
		},
		{
			name:        "invalid ip",
			subnetID:    1,
			ipAddress:   "192.168.1.257",
			macAddress:  "00:11:22:33:44:55",
			status:      "reserved",
			hostname:    "server01",
			note:        "",
			expectedErr: "invalid ipv4",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip, err := NewIP(tt.subnetID, tt.ipAddress, tt.macAddress, tt.status, tt.hostname, tt.note)

			require.Error(t, err)
			require.Nil(t, ip)
			require.Contains(t, err.Error(), tt.expectedErr)
		})
	}
}

// TestIP_Validate tests the Validate method.
func TestIP_Validate(t *testing.T) {
	t.Run("valid IP passes validation", func(t *testing.T) {
		ip := &IP{
			SubnetID:   1,
			IPAddress:  "192.168.1.10",
			MACAddress: "00:11:22:33:44:55",
			Status:     StatusAssigned,
			Hostname:   "server01",
			Note:       "Test note",
		}

		err := ip.Validate()
		require.NoError(t, err)
	})

	t.Run("minimal valid IP", func(t *testing.T) {
		ip := &IP{
			SubnetID:   1,
			IPAddress:  "10.0.0.1",
			MACAddress: "",
			Status:     StatusAssigned,
			Hostname:   "h",
			Note:       "",
		}

		err := ip.Validate()
		require.NoError(t, err)
	})
}

// TestIP_ValidateWithinSubnet tests subnet containment validation.
func TestIP_ValidateWithinSubnet(t *testing.T) {
	subnetID := 1
	t.Run("IP within subnet is valid", func(t *testing.T) {
		subnet, err := NewSubnet(1, "Production", "192.168.1.0", 24, nil, "Production network")
		subnet.ID = subnetID
		require.NoError(t, err)

		ip := &IP{
			SubnetID:  subnetID,
			IPAddress: "192.168.1.10",
		}

		err = ip.ValidateWithinSubnet(subnet)
		require.NoError(t, err)
	})

	t.Run("IP at start of range is valid", func(t *testing.T) {
		subnet, err := NewSubnet(1, "Test", "10.0.0.0", 24, nil, "Test")
		subnet.ID = subnetID
		require.NoError(t, err)

		ip := &IP{
			SubnetID:  subnetID,
			IPAddress: "10.0.0.0",
		}

		err = ip.ValidateWithinSubnet(subnet)
		require.NoError(t, err)
	})

	t.Run("IP at end of range is valid", func(t *testing.T) {
		subnet, err := NewSubnet(1, "Test", "10.0.0.0", 24, nil, "Test")
		subnet.ID = subnetID
		require.NoError(t, err)

		ip := &IP{
			SubnetID:  subnetID,
			IPAddress: "10.0.0.255",
		}

		err = ip.ValidateWithinSubnet(subnet)
		require.NoError(t, err)
	})

	t.Run("IP outside subnet range fails", func(t *testing.T) {
		subnet, err := NewSubnet(1, "Production", "192.168.1.0", 24, nil, "Production network")
		subnet.ID = subnetID
		require.NoError(t, err)

		ip := &IP{
			SubnetID:  subnetID,
			IPAddress: "192.168.2.10",
		}

		err = ip.ValidateWithinSubnet(subnet)
		require.Error(t, err)
		require.Contains(t, err.Error(), "not within the subnet range")
	})

	t.Run("nil subnet fails", func(t *testing.T) {
		ip := &IP{
			SubnetID:  subnetID,
			IPAddress: "192.168.1.10",
		}

		err := ip.ValidateWithinSubnet(nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), "subnet is required")
	})

	t.Run("mismatched subnet ID fails", func(t *testing.T) {
		subnet, err := NewSubnet(1, "Production", "192.168.1.0", 24, nil, "Production network")
		require.NoError(t, err)

		ip := &IP{
			SubnetID:  2,
			IPAddress: "192.168.1.10",
		}

		err = ip.ValidateWithinSubnet(subnet)
		require.Error(t, err)
		require.Contains(t, err.Error(), "does not belong to this subnet")
	})

	t.Run("subnet not contains ip valid", func(t *testing.T) {
		subnet, err := NewSubnet(1, "Production", "192.168.1.0", 24, nil, "Production network")
		subnet.ID = subnetID
		require.NoError(t, err)

		ip := &IP{
			SubnetID:  subnetID,
			IPAddress: "192.168.1.256",
		}

		err = ip.ValidateWithinSubnet(subnet)
		require.Error(t, err)
		require.Contains(t, err.Error(), "invalid ipv4")
	})
}

// TestIP_IsNotReservedAddress tests reserved address validation.
func TestIP_IsNotReservedAddress(t *testing.T) {
	t.Run("regular IP address is not reserved", func(t *testing.T) {
		subnet, err := NewSubnet(1, "Production", "192.168.1.0", 24, nil, "Production network")
		require.NoError(t, err)

		ip := &IP{
			SubnetID:  1,
			IPAddress: "192.168.1.10",
		}

		err = ip.IsNotReservedAddress(subnet)
		require.NoError(t, err)
	})

	t.Run("first usable IP is not reserved", func(t *testing.T) {
		subnet, err := NewSubnet(1, "Production", "192.168.1.0", 24, nil, "Production network")
		require.NoError(t, err)

		ip := &IP{
			SubnetID:  1,
			IPAddress: "192.168.1.1",
		}

		err = ip.IsNotReservedAddress(subnet)
		require.NoError(t, err)
	})

	t.Run("last usable IP is not reserved", func(t *testing.T) {
		subnet, err := NewSubnet(1, "Production", "192.168.1.0", 24, nil, "Production network")
		require.NoError(t, err)

		ip := &IP{
			SubnetID:  1,
			IPAddress: "192.168.1.254",
		}

		err = ip.IsNotReservedAddress(subnet)
		require.NoError(t, err)
	})

	t.Run("network address is reserved", func(t *testing.T) {
		subnet, err := NewSubnet(1, "Production", "192.168.1.0", 24, nil, "Production network")
		require.NoError(t, err)

		ip := &IP{
			SubnetID:  1,
			IPAddress: "192.168.1.0",
		}

		err = ip.IsNotReservedAddress(subnet)
		require.Error(t, err)
		require.Contains(t, err.Error(), "cannot allocate network or broadcast address")
	})

	t.Run("broadcast address is reserved", func(t *testing.T) {
		subnet, err := NewSubnet(1, "Production", "192.168.1.0", 24, nil, "Production network")
		require.NoError(t, err)

		ip := &IP{
			SubnetID:  1,
			IPAddress: "192.168.1.255",
		}

		err = ip.IsNotReservedAddress(subnet)
		require.Error(t, err)
		require.Contains(t, err.Error(), "cannot allocate network or broadcast address")
	})

	t.Run("nil subnet fails", func(t *testing.T) {
		ip := &IP{
			SubnetID:  1,
			IPAddress: "192.168.1.10",
		}

		err := ip.IsNotReservedAddress(nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), "subnet is required")
	})
}

// TestIP_IsAssigned tests IsAssigned method.
func TestIP_IsAssigned(t *testing.T) {
	tests := []struct {
		name   string
		status AllocationStatus
		want   bool
	}{
		{
			name:   "assigned status returns true",
			status: StatusAssigned,
			want:   true,
		},
		{
			name:   "reserved status returns false",
			status: StatusReserved,
			want:   false,
		},
		{
			name:   "empty status returns false",
			status: "",
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip := &IP{Status: tt.status}
			got := ip.IsAssigned()
			require.Equal(t, tt.want, got)
		})
	}
}

// TestIP_IsReserved tests IsReserved method.
func TestIP_IsReserved(t *testing.T) {
	tests := []struct {
		name   string
		status AllocationStatus
		want   bool
	}{
		{
			name:   "reserved status returns true",
			status: StatusReserved,
			want:   true,
		},
		{
			name:   "assigned status returns false",
			status: StatusAssigned,
			want:   false,
		},
		{
			name:   "empty status returns false",
			status: "",
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip := &IP{Status: tt.status}
			got := ip.IsReserved()
			require.Equal(t, tt.want, got)
		})
	}
}

// TestIP_EdgeCases tests edge cases.
func TestIP_EdgeCases(t *testing.T) {
	t.Run("hostname exactly 32 chars is valid", func(t *testing.T) {
		hostname := "this-hostname-have-32-characters"
		require.Len(t, hostname, 32)

		ip, err := NewIP(1, "192.168.1.10", "", StatusAssigned, hostname, "")
		require.NoError(t, err)
		require.NotNil(t, ip)
	})

	t.Run("mac address exactly 17 chars is valid", func(t *testing.T) {
		macAddress := "00:11:22:33:44:55"
		require.Len(t, macAddress, 17)

		ip, err := NewIP(1, "192.168.1.10", macAddress, StatusAssigned, "host", "")
		require.NoError(t, err)
		require.NotNil(t, ip)
	})

	t.Run("note exactly 128 chars is valid", func(t *testing.T) {
		note := "This note is exactly 128 characters long and should be valid because it does not exceed the maximum allowed length for notes!!!!"
		require.Len(t, note, 128)

		ip, err := NewIP(1, "192.168.1.10", "", StatusAssigned, "host", note)
		require.NoError(t, err)
		require.NotNil(t, ip)
	})

	t.Run("all optional fields empty is valid", func(t *testing.T) {
		ip, err := NewIP(1, "192.168.1.10", "", StatusAssigned, "h", "")
		require.NoError(t, err)
		require.NotNil(t, ip)
		require.Empty(t, ip.MACAddress)
		require.Empty(t, ip.Note)
	})
}

// TestIP_StatusConstants tests that constants are properly defined.
func TestIP_StatusConstants(t *testing.T) {
	require.Equal(t, StatusAssigned, AllocationStatus("assigned"))
	require.Equal(t, StatusReserved, AllocationStatus("reserved"))
}
