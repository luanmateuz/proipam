package audit

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestGetEventUseCase_Success(t *testing.T) {
	repo := mocks.NewAuditRepositoryMock(t)
	ctx := context.Background()

	event := &entity.AuditEvent{
		ID:           3,
		Action:       entity.AuditUpdate,
		ResourceType: entity.AuditSubnet,
		ResourceID:   1,
		Before:       json.RawMessage(`{"name":"old"}`),
		After:        json.RawMessage(`{"name":"new"}`),
	}

	repo.EXPECT().FindByID(ctx, 3).Return(event, nil).Once()

	got, err := NewGetEventUseCase(repo).Execute(ctx, 3)

	require.NoError(t, err)
	require.Same(t, event, got)
}

func TestGetEventUseCase_NotFound(t *testing.T) {
	repo := mocks.NewAuditRepositoryMock(t)
	ctx := context.Background()

	repo.EXPECT().FindByID(ctx, 99).Return(nil, errors.NewNotFoundError(99, "audit_event")).Once()

	got, err := NewGetEventUseCase(repo).Execute(ctx, 99)

	require.Nil(t, got)

	var notFoundErr *errors.NotFoundError
	require.ErrorAs(t, err, &notFoundErr)
	require.Equal(t, 99, notFoundErr.ID)
}
