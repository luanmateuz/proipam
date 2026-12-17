package iputil

import (
	"fmt"
	"net/netip"
)

const (
	MinManagedPrefix = 8
	MaxManagedPrefix = 30
)

// ParseIPv4 parses an IPv4 address in dotted decimal notation.
func ParseIPv4(ip string) (netip.Addr, error) {
	addr, err := netip.ParseAddr(ip)
	if err != nil || !addr.Is4() {
		return netip.Addr{}, fmt.Errorf("invalid ipv4 address: %q", ip)
	}

	return addr, nil
}

// ValidateIPv4 check if a string is a valid IPv4 address.
func ValidateIPv4(ip string) error {
	_, err := ParseIPv4(ip)
	return err
}

// ValidateCIDR check if a CIDR prefix is valid for IPv4.
func ValidateCIDR(cidr int) error {
	if cidr < 8 || cidr > 32 {
		return fmt.Errorf("cidr prefix must be between 8 and 32, got: %d", cidr)
	}

	return nil
}

func ValidateManagedCIDR(cidr int) error {
	if cidr < MinManagedPrefix || cidr > MaxManagedPrefix {
		return fmt.Errorf("cidr prefix must be between %d and %d, got: %d", MinManagedPrefix, MaxManagedPrefix, cidr)
	}

	return nil
}

// IsNetworkAddress checks if an IP is the network address for the given CIDR.
func IsNetworkAddress(ip string, cidr int) (bool, error) {
	if err := ValidateIPv4(ip); err != nil {
		return false, err
	}

	if err := ValidateCIDR(cidr); err != nil {
		return false, err
	}

	networkIP := GetNetworkAddress(ip, cidr)
	return ip == networkIP, nil
}

// IsBroadcastAddress check if an IP is the broadcast address for the given CIDR.
func IsBroadcastAddress(ip, network string, cidr int) (bool, error) {
	if err := ValidateIPv4(ip); err != nil {
		return false, err
	}

	if err := ValidateIPv4(network); err != nil {
		return false, err
	}

	if err := ValidateCIDR(cidr); err != nil {
		return false, err
	}

	broadcastIP := GetBroadcastAddress(network, cidr)
	return ip == broadcastIP, nil
}

// IsIPInRange checks if an IP address is within a network block.
func IsIPInRange(ip, network string, cidr int) (bool, error) {
	if err := ValidateIPv4(ip); err != nil {
		return false, err
	}

	if err := ValidateIPv4(network); err != nil {
		return false, err
	}

	if err := ValidateCIDR(cidr); err != nil {
		return false, err
	}

	ipUnit := IPToUint32(ip)
	networkUnit := IPToUint32(GetNetworkAddress(network, cidr))
	broadcastUnit := IPToUint32(GetBroadcastAddress(network, cidr))

	return ipUnit >= networkUnit && ipUnit <= broadcastUnit, nil
}

// RangesOverlap reports whether two IPv4 blocks share at least one ip address.
// Two ranges [startA, endA] and [startB, endB] intersect when each one starts at
// or before the other one ends. Adjacent block, such as 10.0.0.0/25 and 10.0.0.128/25, do not overlap.
func RangesOverlap(networkA string, cidrA int, networkB string, cidrB int) (bool, error) {
	if err := ValidateIPv4(networkA); err != nil {
		return false, err
	}

	if err := ValidateIPv4(networkB); err != nil {
		return false, err
	}

	if err := ValidateCIDR(cidrA); err != nil {
		return false, err
	}

	if err := ValidateCIDR(cidrB); err != nil {
		return false, err
	}

	startA := IPToUint32(GetNetworkAddress(networkA, cidrA))
	endA := IPToUint32(GetBroadcastAddress(networkA, cidrA))
	startB := IPToUint32(GetNetworkAddress(networkB, cidrB))
	endB := IPToUint32(GetBroadcastAddress(networkB, cidrB))

	return startA <= endB && startB <= endA, nil
}

func IsSubnetWithinNetworkBlock(subnetNetwork string, subnetCIDR int, blockNetwork string, blockCIDR int) (bool, error) {
	if err := ValidateIPv4(subnetNetwork); err != nil {
		return false, err
	}

	if err := ValidateIPv4(blockNetwork); err != nil {
		return false, err
	}

	if err := ValidateCIDR(subnetCIDR); err != nil {
		return false, err
	}

	if err := ValidateCIDR(blockCIDR); err != nil {
		return false, err
	}

	if subnetCIDR < blockCIDR {
		return false, fmt.Errorf("subnet CIDR /%d must not be shorter than network block CIDR /%d", subnetCIDR, blockCIDR)
	}

	// Check if subnet start is within network block
	subnetStart := IPToUint32(GetNetworkAddress(subnetNetwork, subnetCIDR))
	blockStart := IPToUint32(GetNetworkAddress(blockNetwork, blockCIDR))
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
