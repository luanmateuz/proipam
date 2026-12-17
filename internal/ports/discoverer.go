package ports

import (
	"context"
	"time"
)

type DiscoveryResult struct {
	IPAddress string
	Responded bool
	RTT       time.Duration
}

type Discoverer interface {
	Discovery(ctx context.Context, addresses []string) ([]DiscoveryResult, error)
}
