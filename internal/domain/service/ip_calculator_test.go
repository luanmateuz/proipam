package service

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
)

func TestIPCalculator_EnumerateSubnetIPAddresses(t *testing.T) {
	tests := []struct {
		name     string
		network  string
		cidr     int
		offset   int
		limit    int
		expected []string
	}{
		{
			name:    "first usable IP",
			network: "192.168.0.0",
			cidr:    24,
			offset:  0,
			limit:   2,
			expected: []string{
				"192.168.0.1",
				"192.168.0.2",
			},
		},
		{
			name:    "last usable IPs",
			network: "192.168.0.0",
			cidr:    24,
			offset:  252,
			limit:   3,
			expected: []string{
				"192.168.0.253",
				"192.168.0.254",
			},
		},
		{
			name:    "complete subnet",
			network: "192.168.0.0",
			cidr:    24,
			offset:  0,
			limit:   256,
			expected: func() []string {
				ips := make([]string, 254)
				for i := range 254 {
					ips[i] = fmt.Sprintf("192.168.0.%d", i+1)
				}
				return ips
			}(),
		},
		{
			name:    "limit greater than remaining IPs",
			network: "192.168.0.0",
			cidr:    24,
			offset:  249,
			limit:   20,
			expected: []string{
				"192.168.0.250",
				"192.168.0.251",
				"192.168.0.252",
				"192.168.0.253",
				"192.168.0.254",
			},
		},
		{
			name:     "single IP subnet",
			network:  "192.168.0.0",
			cidr:     32,
			offset:   0,
			limit:    1,
			expected: []string{},
		},
	}

	service := NewIPCalculator()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			subnet := &entity.Subnet{
				Network: tt.network,
				CIDR:    tt.cidr,
			}

			result := service.EnumerateSubnetIPAddresses(
				subnet,
				tt.offset,
				tt.limit,
			)

			require.Len(t, result, len(tt.expected))

			for i, ip := range tt.expected {
				require.Equal(t, ip, result[i].IPAddress)
				require.Equal(
					t,
					entity.StatusAvailable,
					result[i].Status,
				)
			}
		})
	}
}

func TestIPCalculator_EnumerateSubnetIPAddressesInvalid(t *testing.T) {
	tests := []struct {
		name   string
		offset int
		limit  int
	}{
		{
			name:   "offset and limit are negative values",
			offset: -1,
			limit:  -10,
		},
		{
			name:   "offset and limit are zero",
			offset: 0,
			limit:  0,
		},
		{
			name:   "negative offset",
			offset: -1,
			limit:  10,
		},
		{
			name:   "negative limit",
			offset: 0,
			limit:  -1,
		},
		{
			name:   "offset equal to usable IPs",
			offset: 254,
			limit:  10,
		},
		{
			name:   "offset greater than usable IPs",
			offset: 255,
			limit:  10,
		},
	}
	subnet := &entity.Subnet{
		ID:          1,
		NetworkID:   1,
		Network:     "192.168.0.0",
		CIDR:        24,
		Description: "Subnet Test for IP Addresses",
	}

	service := NewIPCalculator()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ipAddress := service.EnumerateSubnetIPAddresses(subnet, tt.offset, tt.limit)

			require.NotNil(t, ipAddress)
			require.Empty(t, ipAddress)
		})
	}
}

func TestIPCalculator_EnumerateSubnetIPAddressesNilSubnet(t *testing.T) {
	service := NewIPCalculator()

	result := service.EnumerateSubnetIPAddresses(nil, 0, 10)

	require.NotNil(t, result)
	require.Empty(t, result)
}

func TestIPCalculator_EnumerateSubnetIPAddresses31CIDR(t *testing.T) {
	subnet := &entity.Subnet{
		ID:          1,
		NetworkID:   1,
		Network:     "192.168.0.0",
		CIDR:        31, // TODO: Check RFC 3021
		Description: "Subnet Test for IP Addresses",
	}

	offset := 0
	limit := 10

	service := NewIPCalculator()
	ipAddress := service.EnumerateSubnetIPAddresses(subnet, offset, limit)

	require.NotNil(t, ipAddress)
	require.Empty(t, ipAddress)
}
