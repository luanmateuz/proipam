package iputil

// GetNetworkAddress calculates the network address from an IP and CIDR
func GetNetworkAddress(ip string, cidr int) string {
	ipUint := IPToUint32(ip)
	mask := getSubnetMask(cidr)
	networkUint := ipUint & mask
	return Uint32ToIP(networkUint)
}

// getSubnetMask calculates the subnet mask for a given CIDR prefix
func getSubnetMask(cidr int) uint32 {
	return ^uint32(0) << (32 - cidr)
}
