package icmp

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"

	"github.com/luanmateuz/proipam/internal/ports"
)

type Mode string

const (
	ModeUnprivileged Mode = "unprivileged"
	ModeRaw          Mode = "raw"
)

const (
	maxSequence      = 65535
	defaultTimeout   = 2 * time.Second
	defaultBatchSize = 256
	readBuffer       = 1500
	payload          = "proipam-discovery"
)

type Options struct {
	Timeout   time.Duration
	BatchSize int
	PreferRaw bool
}

type Prober struct {
	timeout   time.Duration
	batchSize int
	preferRaw bool
}

func New(options Options) *Prober {
	prober := &Prober{
		timeout:   options.Timeout,
		batchSize: options.BatchSize,
		preferRaw: options.PreferRaw,
	}

	if prober.timeout <= 0 {
		prober.timeout = defaultTimeout
	}

	if prober.batchSize <= 0 {
		prober.batchSize = defaultBatchSize
	}

	if prober.batchSize > maxSequence {
		prober.batchSize = maxSequence
	}

	return prober
}

func (p *Prober) Check() (Mode, error) {
	conn, mode, err := p.listen()
	if err != nil {
		return "", err
	}

	return mode, conn.Close()
}

func (p *Prober) listen() (*icmp.PacketConn, Mode, error) {
	order := []Mode{ModeUnprivileged, ModeRaw}
	if p.preferRaw {
		order = []Mode{ModeRaw, ModeUnprivileged}
	}

	var failures []error

	for _, mode := range order {
		conn, err := icmp.ListenPacket(network(mode), "0.0.0.0")
		if err == nil {
			return conn, mode, nil
		}

		failures = append(failures, fmt.Errorf("%s: %w", mode, err))
	}

	return nil, "", fmt.Errorf("icmp: cannot open a probe socket (%w)", errors.Join(failures...))
}

func network(mode Mode) string {
	if mode == ModeRaw {
		return "ip4:icmp"
	}

	return "udp4"
}

func (p *Prober) Probe(ctx context.Context, addresses []string) ([]ports.ProbeResult, error) {
	if len(addresses) == 0 {
		return []ports.ProbeResult{}, nil
	}

	results := make([]ports.ProbeResult, 0, len(addresses))
	for start := 0; start < len(addresses); start += p.batchSize {
		end := min(start+p.batchSize, len(addresses))

		batch, err := p.probeBatch(ctx, addresses[start:end])
		if err != nil {
			return nil, err
		}

		results = append(results, batch...)
	}

	return results, nil
}

// probeBatch sends every address of the batch on one socket, then reads replies until the deadline.
func (p *Prober) probeBatch(ctx context.Context, addresses []string) ([]ports.ProbeResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	conn, mode, err := p.listen()
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	// Channel
	done := make(chan struct{})
	defer close(done)

	go func() {
		select {
		case <-ctx.Done():
			_ = conn.SetReadDeadline(time.Now())
		case <-done:
		}
	}()

	addressOfSequence := make(map[int]string, len(addresses))
	sentAt := make(map[int]time.Time, len(addresses))
	rtt := make(map[string]time.Duration, len(addresses))

	for index, address := range addresses {
		parsed := net.ParseIP(address)
		if parsed == nil || parsed.To4() == nil {
			return nil, fmt.Errorf("icmp: %q is not an IPv4 address", address)
		}

		sequence := index + 1
		addressOfSequence[sequence] = address

		request, err := (&icmp.Message{
			Type: ipv4.ICMPTypeEcho,
			Body: &icmp.Echo{
				ID:   sequence,
				Seq:  sequence,
				Data: []byte(payload),
			},
		}).Marshal(nil)
		if err != nil {
			return nil, fmt.Errorf("icmp: building echo request: %w", err)
		}

		sentAt[sequence] = time.Now()

		if _, err := conn.WriteTo(request, destination(mode, parsed)); err != nil {
			continue
		}
	}

	if err := conn.SetReadDeadline(time.Now().Add(p.timeout)); err != nil {
		return nil, fmt.Errorf("icmp: setting read deadline: %w", err)
	}

	buffer := make([]byte, readBuffer)

	for len(rtt) < len(addresses) {
		read, peer, err := conn.ReadFrom(buffer)
		if err != nil {
			break
		}

		sequence, ok := echoReplySequence(buffer[:read])
		if !ok {
			continue
		}

		address, known := addressOfSequence[sequence]
		if !known {
			continue
		}

		if !peerMatches(peer, address) {
			continue
		}

		if _, already := rtt[address]; !already {
			rtt[address] = time.Since(sentAt[sequence])
		}
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	results := make([]ports.ProbeResult, 0, len(addresses))

	for _, address := range addresses {
		elapsed, responded := rtt[address]

		results = append(results, ports.ProbeResult{
			IPAddress: address,
			Responded: responded,
			RTT:       elapsed,
		})
	}

	return results, nil
}

func destination(mode Mode, ip net.IP) net.Addr {
	if mode == ModeRaw {
		return &net.IPAddr{IP: ip}
	}

	return &net.UDPAddr{IP: ip}
}

func echoReplySequence(packet []byte) (int, bool) {
	message, err := icmp.ParseMessage(ipv4.ICMPTypeEchoReply.Protocol(), packet)
	if err != nil {
		return 0, false
	}

	if message.Type != ipv4.ICMPTypeEchoReply {
		return 0, false
	}

	echo, ok := message.Body.(*icmp.Echo)
	if !ok {
		return 0, false
	}

	return echo.Seq, true
}

func peerMatches(peer net.Addr, address string) bool {
	expected := net.ParseIP(address)
	if expected == nil {
		return false
	}

	switch typed := peer.(type) {
	case *net.UDPAddr:
		return typed.IP.Equal(expected)
	case *net.IPAddr:
		return typed.IP.Equal(expected)
	default:
		return false
	}
}
