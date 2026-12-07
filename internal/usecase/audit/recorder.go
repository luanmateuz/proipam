package audit

import (
	"context"
	"log/slog"
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/internal/usecase/actor"
)

const logType = "audit"

type Recorder struct {
	tx     ports.Transactor
	repo   ports.AuditRepository
	logger *slog.Logger
	now    func() time.Time
}

func NewRecorder(tx ports.Transactor, repo ports.AuditRepository, logger *slog.Logger) *Recorder {
	return &Recorder{
		tx:     tx,
		repo:   repo,
		logger: logger,
		now:    time.Now,
	}
}

func (r *Recorder) Run(ctx context.Context, fn func(ctx context.Context) (*entity.AuditEvent, error)) error {
	var recorder *entity.AuditEvent

	err := r.tx.WithinTx(ctx, func(ctx context.Context) error {
		event, err := fn(ctx)
		if err != nil {
			return err
		}

		if event == nil {
			return nil
		}

		r.fill(ctx, event)

		if err := r.repo.Insert(ctx, event); err != nil {
			return err
		}

		recorder = event

		return nil
	})
	if err != nil {
		return err
	}

	if recorder != nil {
		r.log(ctx, recorder)
	}

	return nil
}

func (r *Recorder) Record(ctx context.Context, event *entity.AuditEvent) error {
	r.fill(ctx, event)

	if err := r.repo.Insert(ctx, event); err != nil {
		return err
	}

	r.log(ctx, event)

	return nil
}

func (r *Recorder) fill(ctx context.Context, event *entity.AuditEvent) {
	event.OccurredAt = r.now().UTC()

	author, ok := actor.From(ctx)
	if !ok {
		event.Actor = entity.AuditActorAnonymous
		event.Credential = entity.AuditCredentialNone

		return
	}

	event.Actor = author.Username

	switch author.TokenType {
	case entity.TokenSession:
		event.Credential = entity.AuditCredentialSession
	case entity.TokenAPI:
		event.Credential = entity.AuditCredentialAPI
	default:
		// --password-reset
		event.Credential = entity.AuditCredentialNone
	}
}

func (r *Recorder) log(ctx context.Context, event *entity.AuditEvent) {
	r.logger.LogAttrs(ctx, slog.LevelInfo, "audit event",
		slog.String("log_type", logType),
		slog.Int("event_id", event.ID),
		slog.Time("occurred_at", event.OccurredAt),
		slog.String("actor", event.Actor),
		slog.String("credential", string(event.Credential)),
		slog.String("action", string(event.Action)),
		slog.String("resource_type", string(event.ResourceType)),
		slog.Int("resource_id", event.ResourceID),
		slog.Any("before", logSnapshot(event.Before)),
		slog.Any("before", logSnapshot(event.Before)),
		slog.Any("after", logSnapshot(event.After)),
	)
}

func CLIContext(ctx context.Context) context.Context {
	return actor.With(ctx, entity.Actor{Username: entity.AuditActorCLI})
}
