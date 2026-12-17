package entity

import "time"

type IPDiscovery struct {
	ID        int
	SubnetID  int
	IPAddress string
	Responded bool
	// Round-Trip Time, is zero when address did not respond
	RTT          time.Duration
	DiscoveredAt time.Time
}

// Answered report whether something answered at this address.
func (d IPDiscovery) Answered() bool {
	return d.Responded
}
