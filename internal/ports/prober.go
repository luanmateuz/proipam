package ports

import (
	"context"
	"time"
)

type ProbeResult struct {
	IPAddress string
	Responded bool
	RTT       time.Duration
}

type Prober interface {
	Probe(ctx context.Context, addresses []string) ([]ProbeResult, error)
}
