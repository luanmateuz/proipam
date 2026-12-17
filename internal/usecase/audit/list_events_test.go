package audit

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestListEventsUseCase_Success(t *testing.T) {
	repo := mocks.NewAuditRepositoryMock(t)
	ctx := context.Background()

	events := []*entity.AuditEvent{
		{ID: 2, OccurredAt: time.Now().UTC(), Action: entity.AuditUpdate, ResourceType: entity.AuditSubnet, ResourceID: 4},
		{ID: 1, OccurredAt: time.Now().UTC(), Action: entity.AuditCreate, ResourceType: entity.AuditSubnet, ResourceID: 4},
	}

	filter := ports.AuditFilter{
		ResourceType: entity.AuditSubnet,
		ResourceID:   4,
		Action:       entity.AuditUpdate,
	}

	// Page 3 with limit 10 skips the first 20 events.
	repo.EXPECT().List(ctx, filter, 10, 20).Return(events, 42, nil).Once()

	output, err := NewListEventsUseCase(repo).Execute(ctx, ListEventsInput{
		ResourceType: entity.AuditSubnet,
		ResourceID:   4,
		Action:       entity.AuditUpdate,
		Page:         3,
		Limit:        10,
	})

	require.NoError(t, err)
	require.Equal(t, events, output.Events)
	require.Equal(t, 42, output.Total)
	require.Equal(t, 3, output.Page)
	require.Equal(t, 10, output.Limit)
}

func TestListEventsUseCase_NoFilters(t *testing.T) {
	repo := mocks.NewAuditRepositoryMock(t)
	ctx := context.Background()

	repo.EXPECT().List(ctx, ports.AuditFilter{}, defaultListLimit, 0).Return([]*entity.AuditEvent{}, 0, nil).Once()

	output, err := NewListEventsUseCase(repo).Execute(ctx, ListEventsInput{})

	require.NoError(t, err)
	require.Empty(t, output.Events)
	require.Zero(t, output.Total)
	require.Equal(t, 1, output.Page)
	require.Equal(t, defaultListLimit, output.Limit)
}

func TestListEventsUseCase_Pagination(t *testing.T) {
	testCases := []struct {
		name       string
		page       int
		limit      int
		wantPage   int
		wantLimit  int
		wantOffset int
	}{
		{name: "zero page and limit use defaults", page: 0, limit: 0, wantPage: 1, wantLimit: defaultListLimit, wantOffset: 0},
		{name: "negative page and limit use defaults", page: -3, limit: -1, wantPage: 1, wantLimit: defaultListLimit, wantOffset: 0},
		{name: "limit above max is capped", page: 2, limit: 1000, wantPage: 2, wantLimit: maxListLimit, wantOffset: maxListLimit},
		{name: "limit at max is kept", page: 1, limit: maxListLimit, wantPage: 1, wantLimit: maxListLimit, wantOffset: 0},
		{name: "limit of one", page: 5, limit: 1, wantPage: 5, wantLimit: 1, wantOffset: 4},
		{name: "default limit on later page", page: 4, limit: 0, wantPage: 4, wantLimit: defaultListLimit, wantOffset: 3 * defaultListLimit},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			repo := mocks.NewAuditRepositoryMock(t)
			ctx := context.Background()

			repo.EXPECT().List(ctx, ports.AuditFilter{}, tc.wantLimit, tc.wantOffset).Return(nil, 0, nil).Once()

			output, err := NewListEventsUseCase(repo).Execute(ctx, ListEventsInput{Page: tc.page, Limit: tc.limit})

			require.NoError(t, err)
			require.Equal(t, tc.wantPage, output.Page)
			require.Equal(t, tc.wantLimit, output.Limit)
		})
	}
}

func TestListEventsUseCase_ValidFilters(t *testing.T) {
	resourceTypes := []entity.AuditResourceType{
		entity.AuditOrganization, entity.AuditNetwork, entity.AuditSubnet, entity.AuditIP, entity.AuditAdmin,
	}
	actions := []entity.AuditAction{
		entity.AuditCreate, entity.AuditUpdate, entity.AuditDelete, entity.AuditDiscoveryStart, entity.AuditDiscoveryFinish,
	}

	for _, resourceType := range resourceTypes {
		t.Run(string(resourceType), func(t *testing.T) {
			repo := mocks.NewAuditRepositoryMock(t)
			ctx := context.Background()

			repo.EXPECT().List(ctx, ports.AuditFilter{ResourceType: resourceType}, defaultListLimit, 0).Return(nil, 0, nil).Once()

			_, err := NewListEventsUseCase(repo).Execute(ctx, ListEventsInput{ResourceType: resourceType})
			require.NoError(t, err)
		})
	}

	for _, action := range actions {
		t.Run(string(action), func(t *testing.T) {
			repo := mocks.NewAuditRepositoryMock(t)
			ctx := context.Background()

			repo.EXPECT().List(ctx, ports.AuditFilter{Action: action}, defaultListLimit, 0).Return(nil, 0, nil).Once()

			_, err := NewListEventsUseCase(repo).Execute(ctx, ListEventsInput{Action: action})
			require.NoError(t, err)
		})
	}
}

func TestListEventsUseCase_ValidationErrors(t *testing.T) {
	testCases := []struct {
		name      string
		input     ListEventsInput
		wantField string
	}{
		{
			name:      "invalid resource type",
			input:     ListEventsInput{ResourceType: "vlan"},
			wantField: "resourceType",
		},
		{
			name:      "invalid action",
			input:     ListEventsInput{Action: "rename"},
			wantField: "action",
		},
		{
			name:      "negative resource id",
			input:     ListEventsInput{ResourceID: -1},
			wantField: "resourceId",
		},
		{
			name:      "resource type is checked before action",
			input:     ListEventsInput{ResourceType: "vlan", Action: "rename"},
			wantField: "resourceType",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			repo := mocks.NewAuditRepositoryMock(t)

			output, err := NewListEventsUseCase(repo).Execute(context.Background(), tc.input)

			require.Nil(t, output)

			var validationErr *errors.ValidationError
			require.ErrorAs(t, err, &validationErr)
			require.Equal(t, tc.wantField, validationErr.Field)
		})
	}
}

func TestListEventsUseCase_RepositoryError(t *testing.T) {
	repo := mocks.NewAuditRepositoryMock(t)
	ctx := context.Background()

	repoErr := errors.NewInternalError("query failed", nil)
	repo.EXPECT().List(ctx, ports.AuditFilter{}, defaultListLimit, 0).Return(nil, 0, repoErr).Once()

	output, err := NewListEventsUseCase(repo).Execute(ctx, ListEventsInput{})

	require.Nil(t, output)

	var internalErr *errors.InternalError
	require.ErrorAs(t, err, &internalErr)
	require.Same(t, repoErr, internalErr)
}
