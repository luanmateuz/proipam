package audit

import (
	"bytes"
	"context"
	"encoding/json"
	stderrors "errors"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/internal/usecase/actor"
	"github.com/luanmateuz/proipam/pkg/errors"
)

type fakeTx struct {
	calls int
	err   error
}

var _ ports.Transactor = (*fakeTx)(nil)

func (f *fakeTx) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	f.calls++

	if f.err != nil {
		return f.err
	}

	return fn(ctx)
}

var fixedNow = time.Date(2024, 3, 10, 14, 30, 0, 0, time.FixedZone("BRT", -3*60*60))

func newTestRecorder(t *testing.T) (*Recorder, *fakeTx, *mocks.AuditRepositoryMock) {
	t.Helper()

	tx := &fakeTx{}
	repo := mocks.NewAuditRepositoryMock(t)

	recorder := NewRecorder(tx, repo, slog.New(slog.DiscardHandler))
	recorder.now = func() time.Time { return fixedNow }

	return recorder, tx, repo
}

func sampleEvent() *entity.AuditEvent {
	return &entity.AuditEvent{
		Action:       entity.AuditCreate,
		ResourceType: entity.AuditSubnet,
		ResourceID:   42,
		After:        json.RawMessage(`{"name":"lan"}`),
	}
}

func TestNewRecorder_UsesWallClock(t *testing.T) {
	recorder := NewRecorder(&fakeTx{}, mocks.NewAuditRepositoryMock(t), slog.New(slog.DiscardHandler))

	require.NotNil(t, recorder.now)

	before := time.Now()
	got := recorder.now()
	require.False(t, got.Before(before))
}

func TestRecorderRun_InsertsFilledEvent(t *testing.T) {
	recorder, tx, repo := newTestRecorder(t)
	ctx := actor.With(context.Background(), entity.Actor{Username: "admin", TokenType: entity.TokenSession})

	var inserted *entity.AuditEvent

	repo.EXPECT().Insert(ctx, mock.Anything).RunAndReturn(func(_ context.Context, event *entity.AuditEvent) error {
		event.ID = 7
		inserted = event

		return nil
	}).Once()

	fnCalls := 0
	err := recorder.Run(ctx, func(fnCtx context.Context) (*entity.AuditEvent, error) {
		fnCalls++

		require.Equal(t, ctx, fnCtx)

		return sampleEvent(), nil
	})

	require.NoError(t, err)
	require.Equal(t, 1, tx.calls)
	require.Equal(t, 1, fnCalls)
	require.NotNil(t, inserted)
	require.Equal(t, 7, inserted.ID)
	require.Equal(t, fixedNow.UTC(), inserted.OccurredAt)
	require.Equal(t, time.UTC, inserted.OccurredAt.Location())
	require.Equal(t, "admin", inserted.Actor)
	require.Equal(t, entity.AuditCredentialSession, inserted.Credential)
	require.Equal(t, entity.AuditCreate, inserted.Action)
	require.Equal(t, entity.AuditSubnet, inserted.ResourceType)
	require.Equal(t, 42, inserted.ResourceID)
	require.JSONEq(t, `{"name":"lan"}`, string(inserted.After))
}

func TestRecorderRun_FnErrorInsertsNothing(t *testing.T) {
	recorder, tx, _ := newTestRecorder(t)

	fnErr := errors.NewValidationError("name", "name is required")

	err := recorder.Run(context.Background(), func(context.Context) (*entity.AuditEvent, error) {
		return sampleEvent(), fnErr
	})

	var validationErr *errors.ValidationError
	require.ErrorAs(t, err, &validationErr)
	require.Same(t, fnErr, validationErr)
	require.Equal(t, 1, tx.calls)
}

func TestRecorderRun_NilEventInsertsNothing(t *testing.T) {
	recorder, tx, _ := newTestRecorder(t)

	err := recorder.Run(context.Background(), func(context.Context) (*entity.AuditEvent, error) {
		return nil, nil
	})

	require.NoError(t, err)
	require.Equal(t, 1, tx.calls)
}

func TestRecorderRun_InsertErrorIsReturned(t *testing.T) {
	recorder, _, repo := newTestRecorder(t)
	ctx := context.Background()

	insertErr := errors.NewInternalError("database is locked", nil)
	repo.EXPECT().Insert(ctx, mock.Anything).Return(insertErr).Once()

	err := recorder.Run(ctx, func(context.Context) (*entity.AuditEvent, error) {
		return sampleEvent(), nil
	})

	var internalErr *errors.InternalError
	require.ErrorAs(t, err, &internalErr)
	require.Same(t, insertErr, internalErr)
}

func TestRecorderRun_TransactorErrorIsReturned(t *testing.T) {
	recorder, tx, _ := newTestRecorder(t)
	tx.err = errors.NewInternalError("cannot begin transaction", nil)

	fnCalls := 0
	err := recorder.Run(context.Background(), func(context.Context) (*entity.AuditEvent, error) {
		fnCalls++
		return sampleEvent(), nil
	})

	var internalErr *errors.InternalError
	require.ErrorAs(t, err, &internalErr)
	require.Zero(t, fnCalls)
}

func TestRecorderFill_Actors(t *testing.T) {
	testCases := []struct {
		name           string
		ctx            context.Context
		wantActor      string
		wantCredential entity.AuditCredential
	}{
		{
			name:           "session token",
			ctx:            actor.With(context.Background(), entity.Actor{Username: "admin", TokenType: entity.TokenSession}),
			wantActor:      "admin",
			wantCredential: entity.AuditCredentialSession,
		},
		{
			name:           "api token",
			ctx:            actor.With(context.Background(), entity.Actor{Username: "automation", TokenType: entity.TokenAPI}),
			wantActor:      "automation",
			wantCredential: entity.AuditCredentialAPI,
		},
		{
			name:           "no actor",
			ctx:            context.Background(),
			wantActor:      entity.AuditActorAnonymous,
			wantCredential: entity.AuditCredentialNone,
		},
		{
			name:           "cli context",
			ctx:            CLIContext(context.Background()),
			wantActor:      entity.AuditActorCLI,
			wantCredential: entity.AuditCredentialNone,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name+"/run", func(t *testing.T) {
			recorder, _, repo := newTestRecorder(t)

			var inserted *entity.AuditEvent
			repo.EXPECT().Insert(tc.ctx, mock.Anything).RunAndReturn(func(_ context.Context, event *entity.AuditEvent) error {
				inserted = event
				return nil
			}).Once()

			err := recorder.Run(tc.ctx, func(context.Context) (*entity.AuditEvent, error) {
				return sampleEvent(), nil
			})

			require.NoError(t, err)
			require.NotNil(t, inserted)
			require.Equal(t, tc.wantActor, inserted.Actor)
			require.Equal(t, tc.wantCredential, inserted.Credential)
			require.Equal(t, fixedNow.UTC(), inserted.OccurredAt)
		})

		t.Run(tc.name+"/record", func(t *testing.T) {
			recorder, _, repo := newTestRecorder(t)

			event := sampleEvent()
			repo.EXPECT().Insert(tc.ctx, event).Return(nil).Once()

			require.NoError(t, recorder.Record(tc.ctx, event))
			require.Equal(t, tc.wantActor, event.Actor)
			require.Equal(t, tc.wantCredential, event.Credential)
			require.Equal(t, fixedNow.UTC(), event.OccurredAt)
		})
	}
}

func TestRecorderRecord_DoesNotUseTransaction(t *testing.T) {
	recorder, tx, repo := newTestRecorder(t)
	ctx := context.Background()

	event := sampleEvent()
	repo.EXPECT().Insert(ctx, event).Return(nil).Once()

	require.NoError(t, recorder.Record(ctx, event))
	require.Zero(t, tx.calls)
}

func TestRecorderRecord_InsertErrorIsReturned(t *testing.T) {
	recorder, _, repo := newTestRecorder(t)
	ctx := context.Background()

	insertErr := stderrors.New("disk full")
	repo.EXPECT().Insert(ctx, mock.Anything).Return(insertErr).Once()

	err := recorder.Record(ctx, sampleEvent())

	require.ErrorIs(t, err, insertErr)
}

func TestRecorder_LogsEventAfterInsert(t *testing.T) {
	var buf bytes.Buffer

	repo := mocks.NewAuditRepositoryMock(t)
	recorder := NewRecorder(&fakeTx{}, repo, slog.New(slog.NewJSONHandler(&buf, nil)))
	recorder.now = func() time.Time { return fixedNow }

	ctx := actor.With(context.Background(), entity.Actor{Username: "admin", TokenType: entity.TokenAPI})

	repo.EXPECT().Insert(ctx, mock.Anything).RunAndReturn(func(_ context.Context, event *entity.AuditEvent) error {
		event.ID = 9
		return nil
	}).Once()

	err := recorder.Run(ctx, func(context.Context) (*entity.AuditEvent, error) {
		return sampleEvent(), nil
	})
	require.NoError(t, err)

	var record map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &record))

	require.Equal(t, "audit event", record["msg"])
	require.Equal(t, logType, record["log_type"])
	require.InDelta(t, 9, record["event_id"], 0)
	require.Equal(t, "admin", record["actor"])
	require.Equal(t, string(entity.AuditCredentialAPI), record["credential"])
	require.Equal(t, string(entity.AuditCreate), record["action"])
	require.Equal(t, string(entity.AuditSubnet), record["resource_type"])
	require.InDelta(t, 42, record["resource_id"], 0)
	require.Nil(t, record["before"])
	require.Equal(t, map[string]any{"name": "lan"}, record["after"])
}

func TestRecorder_DoesNotLogWhenNothingInserted(t *testing.T) {
	var buf bytes.Buffer

	recorder := NewRecorder(&fakeTx{}, mocks.NewAuditRepositoryMock(t), slog.New(slog.NewJSONHandler(&buf, nil)))

	err := recorder.Run(context.Background(), func(context.Context) (*entity.AuditEvent, error) {
		return nil, nil
	})
	require.NoError(t, err)

	err = recorder.Run(context.Background(), func(context.Context) (*entity.AuditEvent, error) {
		return nil, stderrors.New("boom")
	})
	require.Error(t, err)

	require.Zero(t, buf.Len())
}

func TestCLIContext(t *testing.T) {
	author, ok := actor.From(CLIContext(context.Background()))

	require.True(t, ok)
	require.Equal(t, entity.AuditActorCLI, author.Username)
	require.Empty(t, author.TokenType)
}
