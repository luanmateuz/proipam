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

func TestGetNetworkUseCase_Success(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	expectedNetwork := &entity.Network{
		ID:             1,
		OrganizationID: 1,
		Network:        "172.10.0.0",
		CIDR:           16,
		Tags:           []string{"test", "homelab"},
		CreatedAt:      time.Now().Add(-24 * time.Hour),
		UpdatedAt:      time.Now(),
	}

	input := GetNetworkInput{
		ID: 1,
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(expectedNetwork, nil).Once()

	useCase := NewGetNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Network)

	assert.Equal(t, expectedNetwork.ID, output.Network.ID)
	assert.Equal(t, expectedNetwork.OrganizationID, output.Network.OrganizationID)
	assert.Equal(t, expectedNetwork.Network, output.Network.Network)
	assert.Equal(t, expectedNetwork.CIDR, output.Network.CIDR)
	assert.Equal(t, expectedNetwork.Description, output.Network.Description)
	assert.Equal(t, expectedNetwork.Tags, output.Network.Tags)
	assert.Equal(t, expectedNetwork.CreatedAt, output.Network.CreatedAt)
	assert.Equal(t, expectedNetwork.UpdatedAt, output.Network.UpdatedAt)

	mockNetworkRepo.AssertExpectations(t)
}

func TestGetNetworkUseCase_NetworkNotFound(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	input := GetNetworkInput{
		ID: 999,
	}

	notFoundErr := errors.NewNotFoundError(input.ID, "network")
	mockNetworkRepo.EXPECT().FindByID(ctx, input.ID).Return(nil, notFoundErr).Once()

	useCase := NewGetNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	assert.Equal(t, notFoundErr, err)
	assert.Contains(t, err.Error(), "not found")

	mockNetworkRepo.AssertExpectations(t)
}

func TestGetNetworkUseCase_RepositoryError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	input := GetNetworkInput{
		ID: 999,
	}

	dbError := errors.NewInternalError("failed to find network", nil)
	mockNetworkRepo.EXPECT().FindByID(ctx, input.ID).Return(nil, dbError).Once()

	useCase := NewGetNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	assert.Equal(t, dbError, err)

	mockNetworkRepo.AssertExpectations(t)
}

func TestGetNetworkUseCase_NetworkWithoutTags(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	expectedNetwork := &entity.Network{
		ID:             2,
		OrganizationID: 2,
		Network:        "172.30.0.0",
		CIDR:           16,
		Description:    "network without tags",
		Tags:           nil,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	input := GetNetworkInput{
		ID: 2,
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 2).Return(expectedNetwork, nil).Once()

	useCase := NewGetNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	assert.Nil(t, output.Network.Tags)

	mockNetworkRepo.AssertExpectations(t)
}

func TestGetNetworkUseCase_DifferentNetworkIDs(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	testCases := []struct {
		name      string
		networkID int
	}{
		{"Network ID 1", 1},
		{"Network ID 10", 10},
		{"Network ID 100", 100},
		{"Network ID 1000", 1000},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			expectedNetwork := &entity.Network{
				ID:             tc.networkID,
				OrganizationID: 2,
				Network:        "172.30.0.0",
				CIDR:           16,
				Description:    "network without tags",
				Tags:           nil,
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
			}

			input := GetNetworkInput{
				ID: tc.networkID,
			}
			mockNetworkRepo.EXPECT().FindByID(ctx, tc.networkID).Return(expectedNetwork, nil).Once()

			useCase := NewGetNetworkUseCase(mockNetworkRepo)

			output, err := useCase.Execute(ctx, input)

			require.NoError(t, err)
			require.NotNil(t, output)
			require.NotNil(t, output.Network)

			assert.Equal(t, expectedNetwork.ID, output.Network.ID)
		})
	}
}
