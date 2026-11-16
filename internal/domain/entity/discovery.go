package entity

import "time"

type AddressProbe struct {
	ID        int
	SubnetID  int
	IPAddress string
	Responded bool
	// Round-Trip Time, is zero when address did not respond
	RTT      time.Duration
	ProbedAt time.Time
}

// Answered report whether something answered at this address.
func (p AddressProbe) Answered() bool {
	return p.Responded
}
