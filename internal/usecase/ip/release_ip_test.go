package ip

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestReleaseIPUseCase_Success(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	ctx := context.Background()

	mockIPRepo.EXPECT().Delete(ctx, 1).Return(nil).Once()

	useCase := NewReleaseIPUseCase(mockIPRepo)

	output, err := useCase.Execute(ctx, ReleaseIPInput{ID: 1})

	require.NoError(t, err)
	require.NotNil(t, output)
	require.True(t, output.Success)

	mockIPRepo.AssertExpectations(t)
}

func TestReleaseIPUseCase_Error(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	ctx := context.Background()

	dbError := errors.NewInternalError("failed to delete ip allocation", nil)
	mockIPRepo.EXPECT().Delete(ctx, 1).Return(dbError).Once()

	useCase := NewReleaseIPUseCase(mockIPRepo)

	output, err := useCase.Execute(ctx, ReleaseIPInput{ID: 1})

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, dbError, err)

	mockIPRepo.AssertExpectations(t)
}

func TestReleaseIPUseCase_NotFound(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	ctx := context.Background()

	notFoundErr := errors.NewNotFoundError(999, "ip")
	mockIPRepo.EXPECT().Delete(ctx, 999).Return(notFoundErr).Once()

	useCase := NewReleaseIPUseCase(mockIPRepo)

	output, err := useCase.Execute(ctx, ReleaseIPInput{ID: 999})

	require.Error(t, err)
	require.Nil(t, output)

	notFound := &errors.NotFoundError{}
	require.ErrorAs(t, err, &notFound)
	require.Equal(t, 999, notFound.ID)
	require.Equal(t, "ip", notFound.Resource)

	mockIPRepo.AssertExpectations(t)
}
