package audit

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/pkg/errors"
)

type snapshotResource struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// unmarshalable cannot be serialized by encoding/json.
type unmarshalable struct {
	Ch chan int `json:"ch"`
}

func TestSnapshot_Nil(t *testing.T) {
	data, err := Snapshot(nil)

	require.NoError(t, err)
	require.Nil(t, data)
}

func TestSnapshot_RawMessagePassthrough(t *testing.T) {
	raw := json.RawMessage(`{"id":1,`)

	data, err := Snapshot(raw)

	require.NoError(t, err)
	require.Equal(t, raw, data)
}

func TestSnapshot_Marshals(t *testing.T) {
	data, err := Snapshot(snapshotResource{ID: 1, Name: "lan"})

	require.NoError(t, err)
	require.JSONEq(t, `{"id":1,"name":"lan"}`, string(data))
}

func TestSnapshot_MarshalErrorIsInternalError(t *testing.T) {
	data, err := Snapshot(unmarshalable{Ch: make(chan int)})

	require.Nil(t, data)

	var internalErr *errors.InternalError
	require.ErrorAs(t, err, &internalErr)
	require.Error(t, internalErr.Cause)

	var unsupported *json.UnsupportedTypeError
	require.ErrorAs(t, err, &unsupported)
}

func TestNew_BuildsEvent(t *testing.T) {
	before := json.RawMessage(`{"id":3,"name":"old"}`)

	event, err := New(entity.AuditUpdate, entity.AuditNetwork, 3, before, snapshotResource{ID: 3, Name: "new"})

	require.NoError(t, err)
	require.Equal(t, entity.AuditUpdate, event.Action)
	require.Equal(t, entity.AuditNetwork, event.ResourceType)
	require.Equal(t, 3, event.ResourceID)
	require.Equal(t, before, event.Before)
	require.JSONEq(t, `{"id":3,"name":"new"}`, string(event.After))

	// The recorder fills these.
	require.Zero(t, event.ID)
	require.True(t, event.OccurredAt.IsZero())
	require.Empty(t, event.Actor)
	require.Empty(t, event.Credential)
}

func TestNew_BeforeMarshalError(t *testing.T) {
	event, err := New(entity.AuditUpdate, entity.AuditNetwork, 1, unmarshalable{Ch: make(chan int)}, nil)

	require.Nil(t, event)

	var internalErr *errors.InternalError
	require.ErrorAs(t, err, &internalErr)
}

func TestNew_AfterMarshalError(t *testing.T) {
	event, err := New(entity.AuditUpdate, entity.AuditNetwork, 1, nil, unmarshalable{Ch: make(chan int)})

	require.Nil(t, event)

	var internalErr *errors.InternalError
	require.ErrorAs(t, err, &internalErr)
}

func TestCreated(t *testing.T) {
	event, err := Created(entity.AuditOrganization, 5, snapshotResource{ID: 5, Name: "acme"})

	require.NoError(t, err)
	require.Equal(t, entity.AuditCreate, event.Action)
	require.Equal(t, entity.AuditOrganization, event.ResourceType)
	require.Equal(t, 5, event.ResourceID)
	require.Nil(t, event.Before)
	require.JSONEq(t, `{"id":5,"name":"acme"}`, string(event.After))
}

func TestUpdated(t *testing.T) {
	before := json.RawMessage(`{"id":5,"name":"acme"}`)

	event, err := Updated(entity.AuditOrganization, 5, before, snapshotResource{ID: 5, Name: "acme inc"})

	require.NoError(t, err)
	require.Equal(t, entity.AuditUpdate, event.Action)
	require.Equal(t, before, event.Before)
	require.JSONEq(t, `{"id":5,"name":"acme inc"}`, string(event.After))
}

func TestUpdated_NilBefore(t *testing.T) {
	event, err := Updated(entity.AuditAdmin, 1, nil, snapshotResource{ID: 1})

	require.NoError(t, err)
	require.Empty(t, event.Before)
}

func TestDeleted(t *testing.T) {
	event, err := Deleted(entity.AuditIP, 8, snapshotResource{ID: 8, Name: "host"})

	require.NoError(t, err)
	require.Equal(t, entity.AuditDelete, event.Action)
	require.Equal(t, entity.AuditIP, event.ResourceType)
	require.Equal(t, 8, event.ResourceID)
	require.JSONEq(t, `{"id":8,"name":"host"}`, string(event.Before))
	require.Nil(t, event.After)
}

func TestDeleted_MarshalError(t *testing.T) {
	event, err := Deleted(entity.AuditIP, 8, unmarshalable{Ch: make(chan int)})

	require.Nil(t, event)

	var internalErr *errors.InternalError
	require.ErrorAs(t, err, &internalErr)
}

func TestLogSnapshot_Marshal(t *testing.T) {
	testCases := []struct {
		name     string
		snapshot logSnapshot
		want     string
	}{
		{name: "nil", snapshot: nil, want: "null"},
		{name: "empty", snapshot: logSnapshot{}, want: "null"},
		{name: "object", snapshot: logSnapshot(`{"id":1}`), want: `{"id":1}`},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			data, err := tc.snapshot.MarshalJSON()
			require.NoError(t, err)
			require.Equal(t, tc.want, string(data))

			text, err := tc.snapshot.MarshalText()
			require.NoError(t, err)
			require.Equal(t, tc.want, string(text))
		})
	}
}

func TestLogSnapshot_EmbeddedInJSON(t *testing.T) {
	data, err := json.Marshal(map[string]any{
		"before": logSnapshot(nil),
		"after":  logSnapshot(`{"id":1}`),
	})

	require.NoError(t, err)
	require.JSONEq(t, `{"before":null,"after":{"id":1}}`, string(data))
}
