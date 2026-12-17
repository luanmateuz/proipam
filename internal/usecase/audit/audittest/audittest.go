package audittest

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/internal/usecase/audit"
	"github.com/luanmateuz/proipam/pkg/errors"
)

// Transactor runs fn directly and counts how many units of work were opened.
type Transactor struct {
	mutex sync.Mutex
	calls int
}

var _ ports.Transactor = (*Transactor)(nil)

func (t *Transactor) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	t.mutex.Lock()
	t.calls++
	t.mutex.Unlock()

	return fn(ctx)
}

// Calls returns how many times WithinTx was called.
func (t *Transactor) Calls() int {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	return t.calls
}

// Repository keeps the inserted events in memory.
type Repository struct {
	mutex     sync.Mutex
	events    []*entity.AuditEvent
	insertErr error
}

var _ ports.AuditRepository = (*Repository)(nil)

func (r *Repository) Insert(_ context.Context, event *entity.AuditEvent) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.insertErr != nil {
		return r.insertErr
	}

	event.ID = len(r.events) + 1
	r.events = append(r.events, event)

	return nil
}

func (r *Repository) List(_ context.Context, _ ports.AuditFilter, _, _ int) ([]*entity.AuditEvent, int64, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	events := make([]*entity.AuditEvent, len(r.events))
	copy(events, r.events)

	return events, int64(len(events)), nil
}

func (r *Repository) FindByID(_ context.Context, id int) (*entity.AuditEvent, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	for _, event := range r.events {
		if event.ID == id {
			return event, nil
		}
	}

	return nil, errors.NewNotFoundError(id, "audit_event")
}

func (r *Repository) LatestOccurredAt(_ context.Context, action entity.AuditAction, resourceType entity.AuditResourceType) (map[int]time.Time, error) {
	latest := map[int]time.Time{}

	for _, event := range r.Events() {
		if event.Action == action && event.ResourceType == resourceType {
			latest[event.ResourceID] = event.OccurredAt
		}
	}

	return latest, nil
}

func (r *Repository) OccurredSince(_ context.Context, since time.Time) ([]time.Time, error) {
	var occurredAt []time.Time

	for _, event := range r.Events() {
		if !event.OccurredAt.Before(since) {
			occurredAt = append(occurredAt, event.OccurredAt)
		}
	}

	return occurredAt, nil
}

// FailInsert makes every following Insert return err.
func (r *Repository) FailInsert(err error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.insertErr = err
}

// Events returns a copy of the inserted events, oldest first.
func (r *Repository) Events() []*entity.AuditEvent {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	events := make([]*entity.AuditEvent, len(r.events))
	copy(events, r.events)

	return events
}

// Last returns the most recent event, or nil when nothing was recorded.
func (r *Repository) Last() *entity.AuditEvent {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if len(r.events) == 0 {
		return nil
	}

	return r.events[len(r.events)-1]
}

// Recorder bundles an audit.Recorder with the fakes behind it.
type Recorder struct {
	*audit.Recorder

	Tx   *Transactor
	Repo *Repository
}

// New returns a recorder backed by in-memory fakes that discards its log output.
func New() *Recorder {
	tx := &Transactor{}
	repo := &Repository{}

	return &Recorder{
		Recorder: audit.NewRecorder(tx, repo, slog.New(slog.DiscardHandler)),
		Tx:       tx,
		Repo:     repo,
	}
}
