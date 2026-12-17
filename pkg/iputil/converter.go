package iputil

import (
	"encoding/binary"
	"fmt"
	"net"
)

// IPToUnit32 converts an IPv4 address string to uint32.
func IPToUint32(ip string) uint32 {
	addr, err := ParseIPv4(ip)
	if err != nil {
		return 0
	}

	octets := addr.As4()

	return binary.BigEndian.Uint32(octets[:])
}

// Uint32ToIP converts a uint32 to an IPv4 address string.
func Uint32ToIP(n uint32) string {
	ip := make(net.IP, 4)
	binary.BigEndian.PutUint32(ip, n)
	return ip.String()
}

// FormatCIDR formats network and CIDR as CIDR notation.
func FormatCIDR(network string, cidr int) string {
	return fmt.Sprintf("%s/%d", network, cidr)
}
