package network

import (
	"context"
	"testing"
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListNetworkUseCase_Success(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	expectedNetworks := []*entity.Network{
		{
			ID:             1,
			OrganizationID: 1,
			Network:        "172.10.0.0",
			CIDR:           16,
			Description:    "Network 1",
			Tags:           []string{"tag1", "tag2"},
			CreatedAt:      time.Now().Add(-48 * time.Hour),
			UpdatedAt:      time.Now().Add(-24 * time.Hour),
		},
		{
			ID:             2,
			OrganizationID: 1,
			Network:        "10.0.0.0",
			CIDR:           8,
			Description:    "Network 2",
			Tags:           []string{"tag3"},
			CreatedAt:      time.Now().Add(-72 * time.Hour),
			UpdatedAt:      time.Now().Add(-48 * time.Hour),
		},
		{
			ID:             3,
			OrganizationID: 2,
			Network:        "192.168.0.0",
			CIDR:           16,
			Description:    "Network 3",
			Tags:           nil,
			CreatedAt:      time.Now().Add(-24 * time.Hour),
			UpdatedAt:      time.Now().Add(-12 * time.Hour),
		},
	}

	input := ListNetworkInput{
		Page:  1,
		Limit: 10,
	}

	mockNetworkRepo.EXPECT().FindAll(ctx, 10, 0).Return(expectedNetworks, int64(3), nil).Once()

	useCase := NewListNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Networks)

	assert.Len(t, output.Networks, 3)
	assert.Equal(t, 3, output.Total)
	assert.Equal(t, expectedNetworks, output.Networks)

	assert.Equal(t, 1, output.Networks[0].ID)
	assert.Equal(t, "172.10.0.0", output.Networks[0].Network)
	assert.Equal(t, 16, output.Networks[0].CIDR)

	assert.Equal(t, 2, output.Networks[1].ID)
	assert.Equal(t, "10.0.0.0", output.Networks[1].Network)
	assert.Equal(t, 8, output.Networks[1].CIDR)

	assert.Equal(t, 3, output.Networks[2].ID)
	assert.Equal(t, "192.168.0.0", output.Networks[2].Network)
	assert.Equal(t, 16, output.Networks[2].CIDR)

	mockNetworkRepo.AssertExpectations(t)
}

func TestListNetworkUseCase_EmptyList(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	input := ListNetworkInput{
		Page:  1,
		Limit: 10,
	}

	mockNetworkRepo.EXPECT().FindAll(ctx, 10, 0).Return([]*entity.Network{}, int64(0), nil).Once()

	useCase := NewListNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Networks)

	assert.Len(t, output.Networks, 0)
	assert.Equal(t, 0, output.Total)
	assert.Empty(t, output.Networks)

	mockNetworkRepo.AssertExpectations(t)
}

func TestListNetworkUseCase_RepositoryError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	input := ListNetworkInput{
		Page:  1,
		Limit: 10,
	}

	dbError := errors.NewInternalError("failed to list networks", nil)
	mockNetworkRepo.EXPECT().FindAll(ctx, 10, 0).Return(nil, int64(0), dbError).Once()

	useCase := NewListNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	assert.Equal(t, dbError, err)
	assert.Contains(t, err.Error(), "failed to list networks")

	mockNetworkRepo.AssertExpectations(t)
}

func TestListNetworkUseCase_SingleNetwork(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	expectedNetworks := []*entity.Network{
		{
			ID:             1,
			OrganizationID: 1,
			Network:        "172.10.0.0",
			CIDR:           16,
			Description:    "Single Network",
			Tags:           []string{"single"},
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		},
	}

	input := ListNetworkInput{
		Page:  1,
		Limit: 10,
	}

	mockNetworkRepo.EXPECT().FindAll(ctx, 10, 0).Return(expectedNetworks, int64(1), nil).Once()

	useCase := NewListNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Networks)

	assert.Len(t, output.Networks, 1)
	assert.Equal(t, 1, output.Total)
	assert.Equal(t, 1, output.Networks[0].ID)
	assert.Equal(t, "172.10.0.0", output.Networks[0].Network)
	assert.Equal(t, 16, output.Networks[0].CIDR)

	mockNetworkRepo.AssertExpectations(t)
}

func TestListNetworkUseCase_DefaultLimit(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	expectedNetworks := []*entity.Network{
		{
			ID:             1,
			OrganizationID: 1,
			Network:        "172.10.0.0",
			CIDR:           16,
			Description:    "Network 1",
			Tags:           []string{"tag1"},
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		},
	}

	// No limit provided, should use default of 10
	input := ListNetworkInput{
		Page:  0,
		Limit: 10,
	}

	mockNetworkRepo.EXPECT().FindAll(ctx, 10, 0).Return(expectedNetworks, int64(1), nil).Once()

	useCase := NewListNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	assert.Len(t, output.Networks, 1)
	assert.Equal(t, 1, output.Total)

	mockNetworkRepo.AssertExpectations(t)
}

func TestListNetworkUseCase_WithPagination(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	// First page
	firstPageNetworks := []*entity.Network{
		{
			ID:             1,
			OrganizationID: 1,
			Network:        "172.10.0.0",
			CIDR:           16,
			Description:    "Network 1",
			Tags:           []string{"tag1"},
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		},
		{
			ID:             2,
			OrganizationID: 1,
			Network:        "10.0.0.0",
			CIDR:           8,
			Description:    "Network 2",
			Tags:           []string{"tag2"},
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		},
	}

	input := ListNetworkInput{
		Page:  0,
		Limit: 2,
	}

	mockNetworkRepo.EXPECT().FindAll(ctx, 2, 0).Return(firstPageNetworks, int64(5), nil).Once()

	useCase := NewListNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	assert.Len(t, output.Networks, 2)
	assert.Equal(t, 5, output.Total) // Total records in database
	assert.Equal(t, 1, output.Networks[0].ID)
	assert.Equal(t, 2, output.Networks[1].ID)

	mockNetworkRepo.AssertExpectations(t)
}

func TestListNetworkUseCase_SecondPage(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	// Second page
	secondPageNetworks := []*entity.Network{
		{
			ID:             3,
			OrganizationID: 1,
			Network:        "192.168.0.0",
			CIDR:           16,
			Description:    "Network 3",
			Tags:           []string{"tag3"},
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		},
		{
			ID:             4,
			OrganizationID: 2,
			Network:        "172.20.0.0",
			CIDR:           16,
			Description:    "Network 4",
			Tags:           []string{"tag4"},
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		},
	}

	input := ListNetworkInput{
		Page:  2,
		Limit: 2,
	}

	mockNetworkRepo.EXPECT().FindAll(ctx, 2, 2).Return(secondPageNetworks, int64(5), nil).Once()

	useCase := NewListNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	assert.Len(t, output.Networks, 2)
	assert.Equal(t, 5, output.Total)
	assert.Equal(t, 3, output.Networks[0].ID)
	assert.Equal(t, 4, output.Networks[1].ID)

	mockNetworkRepo.AssertExpectations(t)
}
