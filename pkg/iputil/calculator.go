package iputil

// GetNetworkAddress calculates the network address from an IP and CIDR.
func GetNetworkAddress(ip string, cidr int) string {
	ipUint := IPToUint32(ip)
	mask := getSubnetMask(cidr)
	networkUint := ipUint & mask
	return Uint32ToIP(networkUint)
}

// GetBroadcastAddress calculates the broadcast address for a network.
func GetBroadcastAddress(network string, cidr int) string {
	networkUnit := IPToUint32(network)
	mask := getSubnetMask(cidr)
	broadcastUnit := networkUnit | ^mask
	return Uint32ToIP(broadcastUnit)
}

// getSubnetMask calculates the subnet mask for a given CIDR prefix.
func getSubnetMask(cidr int) uint32 {
	return ^uint32(0) << (32 - cidr)
}

// GetTotalIPs calculates the total number of IP addresses in a CIDR block.
func GetTotalIPs(cidr int) int {
	hostBits := 32 - cidr
	return 1 << hostBits
}

// GetUsableIPs calculates the number of usable ip addresses (excluding network and broadcast addresses).
func GetUsableIPs(cidr int) int {
	totalIPs := GetTotalIPs(cidr)
	if totalIPs <= 2 {
		return 0
	}

	return totalIPs - 2
}

// GetFirstUsableIP returns the first usable IP address (network + 1).
func GetFirstUsableIP(network string, cidr int) string {
	if GetUsableIPs(cidr) == 0 {
		return ""
	}

	networkUnit := IPToUint32(GetNetworkAddress(network, cidr))
	firstUsable := networkUnit + 1
	return Uint32ToIP(firstUsable)
}

// GetLastUsableIP returns the last usable IP address (broadcast - 1).
func GetLastUsableIP(network string, cidr int) string {
	if GetUsableIPs(cidr) == 0 {
		return ""
	}

	broadcastIP := GetBroadcastAddress(network, cidr)
	broadcastUnit := IPToUint32(broadcastIP)
	lastUsable := broadcastUnit - 1
	return Uint32ToIP(lastUsable)
}

// CalculateUtilization calculates the utilization percentage.
func CalculateUtilization(allocatedIPs, totalUsableIPs int) float64 {
	if totalUsableIPs == 0 {
		return 0.0
	}

	return (float64(allocatedIPs) / float64(totalUsableIPs)) * 100.0
}
