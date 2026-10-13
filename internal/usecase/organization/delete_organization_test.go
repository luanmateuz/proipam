package organization

import (
	"context"
	"testing"

	"github.com/luanmateuz/proipam/internal/mocks"
	ipamerrors "github.com/luanmateuz/proipam/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeleteOrganizationUseCase_Success(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	input := DeleteOrganizationInput{
		ID: 1,
	}

	mockOrgRepo.EXPECT().Exists(ctx, 1).Return(true, nil).Once()
	mockOrgRepo.EXPECT().CountNetworkBlocks(ctx, 1).Return(int64(0), nil).Once()

	mockOrgRepo.EXPECT().Delete(ctx, 1).Return(nil).Once()

	useCase := NewDeleteOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	assert.True(t, output.Success)

	mockOrgRepo.AssertExpectations(t)
}

func TestDeleteOrganizationUseCase_Error(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	dbError := ipamerrors.NewInternalError("failed to delete organization", nil)

	input := DeleteOrganizationInput{
		ID: 1,
	}

	mockOrgRepo.EXPECT().Exists(ctx, 1).Return(true, nil).Once()
	mockOrgRepo.EXPECT().CountNetworkBlocks(ctx, 1).Return(int64(0), nil).Once()

	mockOrgRepo.EXPECT().Delete(ctx, 1).Return(dbError).Once()

	useCase := NewDeleteOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "failed to delete organization")

	assert.ErrorAs(t, err, &dbError)

	mockOrgRepo.AssertExpectations(t)
}

func TestDeleteOrganizationUseCase_NotFound(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	input := DeleteOrganizationInput{
		ID: 1,
	}

	mockOrgRepo.EXPECT().Exists(ctx, 1).Return(false, nil).Once()

	useCase := NewDeleteOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "not found")

	mockOrgRepo.AssertExpectations(t)
}

func TestDeleteOrganizationUseCase_ExistsError(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	dbError := ipamerrors.NewInternalError("failed to check organization existence", nil)

	input := DeleteOrganizationInput{
		ID: 1,
	}

	mockOrgRepo.EXPECT().Exists(ctx, 1).Return(false, dbError).Once()

	useCase := NewDeleteOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	assert.Nil(t, output)
	assert.Equal(t, dbError, err)
	assert.ErrorAs(t, err, &dbError)

	mockOrgRepo.AssertExpectations(t)
}

func TestDeleteOrganizationUseCase_OrganizationHasNetworkBlocks(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	input := DeleteOrganizationInput{
		ID: 1,
	}

	mockOrgRepo.EXPECT().Exists(ctx, 1).Return(true, nil).Once()
	mockOrgRepo.EXPECT().CountNetworkBlocks(ctx, 1).Return(int64(5), nil).Once()

	useCase := NewDeleteOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "cannot delete organization with existing network blocks")

	var coreRuleError *ipamerrors.CoreRuleError
	assert.ErrorAs(t, err, &coreRuleError)

	mockOrgRepo.AssertExpectations(t)
}

func TestDeleteOrganizationUseCase_OrganizationHasNetworkBlocksError(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	dbError := ipamerrors.NewInternalError("failed to count network blocks", nil)

	input := DeleteOrganizationInput{
		ID: 1,
	}

	mockOrgRepo.EXPECT().Exists(ctx, 1).Return(true, nil).Once()
	mockOrgRepo.EXPECT().CountNetworkBlocks(ctx, 1).Return(int64(0), dbError).Once()

	useCase := NewDeleteOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "failed to count network blocks")

	assert.ErrorAs(t, err, &dbError)

	mockOrgRepo.AssertExpectations(t)
}
