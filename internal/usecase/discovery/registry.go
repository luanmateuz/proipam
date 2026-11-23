package discovery

import (
	"sync"
	"time"
)

type ScanStatus string

const (
	ScanRunning   ScanStatus = "running"
	ScanCompleted ScanStatus = "completed"
	ScanFailed    ScanStatus = "failed"
)

type Scan struct {
	SubnetID        int
	Status          ScanStatus
	TotalAddresses  int
	DiscoveredCount int
	RespondedCount  int
	StartedAt       time.Time
	FinishedAt      *time.Time
	Error           string
}

func (s *Scan) Running() bool {
	return s.Status == ScanRunning
}

type Registry struct {
	mutex sync.Mutex
	scans map[int]*Scan
}

func NewRegistry() *Registry {
	return &Registry{scans: make(map[int]*Scan)}
}

func (r *Registry) Begin(subnetID, totalAddresses int) (*Scan, bool) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if existing, found := r.scans[subnetID]; found && existing.Status == ScanRunning {
		return copyScan(existing), false
	}

	scan := &Scan{
		SubnetID:       subnetID,
		Status:         ScanRunning,
		TotalAddresses: totalAddresses,
		StartedAt:      time.Now(),
	}

	r.scans[subnetID] = scan

	return copyScan(scan), true
}

func copyScan(scan *Scan) *Scan {
	snapshot := *scan

	if scan.FinishedAt != nil {
		finishedAt := *scan.FinishedAt
		snapshot.FinishedAt = &finishedAt
	}

	return &snapshot
}

func (r *Registry) Progress(subnetID, discovered, responded int) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	scan, found := r.scans[subnetID]
	if !found {
		return
	}

	scan.DiscoveredCount += discovered
	scan.RespondedCount += responded
}

func (r *Registry) Complete(subnetID int) {
	r.finish(subnetID, ScanCompleted, "")
}

func (r *Registry) Fail(subnetID int, reason string) {
	r.finish(subnetID, ScanFailed, reason)
}

func (r *Registry) finish(subnetID int, status ScanStatus, reason string) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	scan, found := r.scans[subnetID]
	if !found {
		return
	}

	finishedAt := time.Now()

	scan.Status = status
	scan.FinishedAt = &finishedAt
	scan.Error = reason
}

func (r *Registry) Get(subnetID int) *Scan {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	scan, found := r.scans[subnetID]
	if !found {
		return nil
	}

	return copyScan(scan)
}
