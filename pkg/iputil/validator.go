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

func IsSubnetWithinNetworkBlock(subnetNetwork string, subnetCIDR int, blockNetwork string, blockCIDR int) (bool, error) {
	if err := ValidateIPv4(subnetNetwork); err != nil {
		return false, err
	}

	if err := ValidateIPv4(blockNetwork); err != nil {
		return false, err
	}

	if err := ValidateCIRD(subnetCIDR); err != nil {
		return false, err
	}

	if err := ValidateCIRD(blockCIDR); err != nil {
		return false, err
	}

	if subnetCIDR <= blockCIDR {
		return false, fmt.Errorf("subnet CIDR /%d must be larger than network block CIDR /%d", subnetCIDR, blockCIDR)
	}

	// Check if subnet start is within network block
	subnetStart := IPToUint32(subnetNetwork)
	blockStart := IPToUint32(blockNetwork)
	blockEnd := IPToUint32(GetBroadcastAddress(blockNetwork, blockCIDR))

	if subnetStart < blockStart || subnetStart > blockEnd {
		return false, nil
	}

	// Check if subnet end is within block
	subnetEnd := IPToUint32(GetBroadcastAddress(subnetNetwork, subnetCIDR))
	if subnetEnd > blockEnd {
		return false, nil
	}

	return true, nil
}
