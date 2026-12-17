package actor

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
)

func TestWithFrom_Roundtrip(t *testing.T) {
	author := entity.Actor{Username: "admin", TokenType: entity.TokenSession}

	ctx := With(context.Background(), author)

	got, ok := From(ctx)

	require.True(t, ok)
	require.Equal(t, author, got)
}

func TestFrom_EmptyContext(t *testing.T) {
	got, ok := From(context.Background())

	require.False(t, ok)
	require.Equal(t, entity.Actor{}, got)
}

func TestWith_OverridesPreviousActor(t *testing.T) {
	first := entity.Actor{Username: "first", TokenType: entity.TokenSession}
	second := entity.Actor{Username: "second", TokenType: entity.TokenAPI}

	parent := With(context.Background(), first)
	child := With(parent, second)

	got, ok := From(child)
	require.True(t, ok)
	require.Equal(t, second, got)

	got, ok = From(parent)
	require.True(t, ok)
	require.Equal(t, first, got)
}

func TestFrom_IgnoresOtherKeys(t *testing.T) {
	type otherKey struct{}

	ctx := context.WithValue(context.Background(), otherKey{}, entity.Actor{Username: "intruder"})

	_, ok := From(ctx)

	require.False(t, ok)
}
