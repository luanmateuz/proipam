package iputil

import (
	"fmt"
	"net"
)

// ValidateIPv4 check if a string is a valid IPv4 address
func ValidateIPv4(ip string) error {

	parsedIP := net.ParseIP(ip)
	if parsedIP == nil || parsedIP.To4() == nil {
		return fmt.Errorf("invalid ipv4 address: %s", ip)
	}

	return nil
}

// ValidateCIRD check if a CIDR prefix is valid for IPv4
func ValidateCIRD(cidr int) error {
	if cidr < 8 || cidr > 32 {
		return fmt.Errorf("cidr prefix must be between 8 and 32, got: %d", cidr)
	}

	return nil
}
