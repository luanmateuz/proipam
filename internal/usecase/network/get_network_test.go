package network

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestGetNetworkUseCase_Success(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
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
	mockNetworkRepo.EXPECT().CountSubnets(ctx, 1).Return(int64(2), nil).Once()
	mockIPRepo.EXPECT().CountByNetworkBlockID(ctx, 1).Return(int64(10), nil).Once()

	useCase := NewGetNetworkUseCase(mockNetworkRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Network)

	require.Equal(t, expectedNetwork.ID, output.Network.ID)
	require.Equal(t, expectedNetwork.OrganizationID, output.Network.OrganizationID)
	require.Equal(t, expectedNetwork.Network, output.Network.Network)
	require.Equal(t, expectedNetwork.CIDR, output.Network.CIDR)
	require.Equal(t, expectedNetwork.Description, output.Network.Description)
	require.Equal(t, expectedNetwork.Tags, output.Network.Tags)
	require.Equal(t, expectedNetwork.CreatedAt, output.Network.CreatedAt)
	require.Equal(t, expectedNetwork.UpdatedAt, output.Network.UpdatedAt)

	require.Equal(t, uint32(2), output.Statistics.SubnetCount)
	require.Equal(t, uint32(10), output.Statistics.AllocatedIPs)
	require.Positive(t, output.Statistics.TotalIPs)
	require.Positive(t, output.Statistics.UsableIPs)

	mockNetworkRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
}

func TestGetNetworkUseCase_NetworkNotFound(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	input := GetNetworkInput{
		ID: 999,
	}

	notFoundErr := errors.NewNotFoundError(input.ID, "network")
	mockNetworkRepo.EXPECT().FindByID(ctx, input.ID).Return(nil, notFoundErr).Once()

	useCase := NewGetNetworkUseCase(mockNetworkRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, notFoundErr, err)
	require.Contains(t, err.Error(), "not found")

	mockNetworkRepo.AssertExpectations(t)
}

func TestGetNetworkUseCase_RepositoryError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	input := GetNetworkInput{
		ID: 999,
	}

	dbError := errors.NewInternalError("failed to find network", nil)
	mockNetworkRepo.EXPECT().FindByID(ctx, input.ID).Return(nil, dbError).Once()

	useCase := NewGetNetworkUseCase(mockNetworkRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, dbError, err)

	mockNetworkRepo.AssertExpectations(t)
}

func TestGetNetworkUseCase_NetworkWithoutTags(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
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
	mockNetworkRepo.EXPECT().CountSubnets(ctx, 2).Return(int64(0), nil).Once()
	mockIPRepo.EXPECT().CountByNetworkBlockID(ctx, 2).Return(int64(0), nil).Once()

	useCase := NewGetNetworkUseCase(mockNetworkRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	require.Nil(t, output.Network.Tags)

	mockNetworkRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
}

func TestGetNetworkUseCase_DifferentNetworkIDs(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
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
			mockNetworkRepo.EXPECT().CountSubnets(ctx, tc.networkID).Return(int64(0), nil).Once()
			mockIPRepo.EXPECT().CountByNetworkBlockID(ctx, tc.networkID).Return(int64(0), nil).Once()

			useCase := NewGetNetworkUseCase(mockNetworkRepo, mockIPRepo, calculator)

			output, err := useCase.Execute(ctx, input)

			require.NoError(t, err)
			require.NotNil(t, output)
			require.NotNil(t, output.Network)

			require.Equal(t, expectedNetwork.ID, output.Network.ID)

			mockNetworkRepo.AssertExpectations(t)
			mockIPRepo.AssertExpectations(t)
		})
	}
}

func TestGetNetworkUseCase_CountSubnetsError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	dbError := errors.NewInternalError("failed to count subnets", nil)

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newExistingNetwork(), nil).Once()
	mockNetworkRepo.EXPECT().CountSubnets(ctx, 1).Return(int64(0), dbError).Once()

	useCase := NewGetNetworkUseCase(mockNetworkRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, GetNetworkInput{ID: 1})

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	mockNetworkRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
}

func TestGetNetworkUseCase_CountAllocationsError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	dbError := errors.NewInternalError("failed to count allocations", nil)

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newExistingNetwork(), nil).Once()
	mockNetworkRepo.EXPECT().CountSubnets(ctx, 1).Return(int64(2), nil).Once()
	mockIPRepo.EXPECT().CountByNetworkBlockID(ctx, 1).Return(int64(0), dbError).Once()

	useCase := NewGetNetworkUseCase(mockNetworkRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, GetNetworkInput{ID: 1})

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	mockNetworkRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
}
