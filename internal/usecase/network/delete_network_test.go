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

var existingNetwork = &entity.Network{
	ID:             1,
	OrganizationID: 1,
	Network:        "172.10.0.0",
	CIDR:           16,
	Description:    "Old Description",
	Tags:           []string{"old-tag"},
	CreatedAt:      time.Now().Add(-48 * time.Hour),
	UpdatedAt:      time.Now().Add(-24 * time.Hour),
}

func TestDeleteNetwork_Success(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	input := DeleteNetworkInput{
		ID: 1,
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(existingNetwork, nil).Once()
	mockNetworkRepo.EXPECT().CountSubnets(ctx, 1).Return(0, nil).Once()
	mockNetworkRepo.EXPECT().Delete(ctx, 1).Return(nil).Once()

	useCase := NewDeleteNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	assert.True(t, output.Success)

	mockNetworkRepo.AssertExpectations(t)
}

func TestDeleteNetwork_Error(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	input := DeleteNetworkInput{
		ID: 1,
	}

	dbError := errors.NewInternalError("failed to delete network block", nil)

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(existingNetwork, nil).Once()
	mockNetworkRepo.EXPECT().CountSubnets(ctx, 1).Return(0, nil).Once()
	mockNetworkRepo.EXPECT().Delete(ctx, 1).Return(dbError).Once()

	useCase := NewDeleteNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	assert.Equal(t, dbError, err)

	mockNetworkRepo.AssertExpectations(t)
}

func TestDeleteNetworkUseCase_NetworkNotFound(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	input := DeleteNetworkInput{
		ID: 999,
	}

	notFoundErr := errors.NewNotFoundError(input.ID, "network")
	mockNetworkRepo.EXPECT().FindByID(ctx, 999).Return(nil, notFoundErr).Once()

	useCase := NewDeleteNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	assert.Equal(t, notFoundErr, err)
	assert.Contains(t, err.Error(), "not found")

	mockNetworkRepo.AssertExpectations(t)
}

func TestDeleteNetworkUseCase_NetworkHasSubnetsError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	input := DeleteNetworkInput{
		ID: 1,
	}

	dbError := errors.NewInternalError("failed to count subnets", nil)
	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(existingNetwork, nil).Once()
	mockNetworkRepo.EXPECT().CountSubnets(ctx, 1).Return(0, dbError).Once()

	useCase := NewDeleteNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	assert.Equal(t, dbError, err)
	assert.Contains(t, err.Error(), "failed to count subnets")

	mockNetworkRepo.AssertExpectations(t)
}

func TestDeleteNetworkUseCase_NetworkHasSubnets(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	input := DeleteNetworkInput{
		ID: 1,
	}

	coreRuleErr := errors.NewCoreRuleError("network_has_subnets", "cannot delete block with existing subnets")
	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(existingNetwork, nil).Once()
	mockNetworkRepo.EXPECT().CountSubnets(ctx, 1).Return(1, nil).Once()

	useCase := NewDeleteNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	assert.Equal(t, coreRuleErr, err)
	assert.Contains(t, err.Error(), "network_has_subnets")

	mockNetworkRepo.AssertExpectations(t)
}
