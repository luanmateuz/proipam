package ip

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/usecase/audit/audittest"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestReleaseIPUseCase_Success(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	allocation := newTestIP(1, 4, "192.168.1.10", "server01")

	mockIPRepo.EXPECT().FindByID(ctx, 1).Return(allocation, nil).Once()
	mockIPRepo.EXPECT().Delete(ctx, 1).Return(nil).Once()

	useCase := NewReleaseIPUseCase(mockIPRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, ReleaseIPInput{ID: 1})

	require.NoError(t, err)
	require.NotNil(t, output)
	require.True(t, output.Success)

	require.Equal(t, 1, rec.Tx.Calls())

	event := requireSingleAuditEvent(t, rec, entity.AuditDelete, entity.AuditIP, 1)
	require.Nil(t, event.After)

	before := decodeIPSnapshot(t, event.Before)
	require.Equal(t, 1, before.ID)
	require.Equal(t, 4, before.SubnetID)
	require.Equal(t, "192.168.1.10", before.IPAddress)
	require.Equal(t, "server01", before.Hostname)
	require.Equal(t, entity.StatusAssigned, before.Status)

	mockIPRepo.AssertExpectations(t)
}

func TestReleaseIPUseCase_Error(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	dbError := errors.NewInternalError("failed to delete ip allocation", nil)
	mockIPRepo.EXPECT().FindByID(ctx, 1).Return(newTestIP(1, 4, "192.168.1.10", "server01"), nil).Once()
	mockIPRepo.EXPECT().Delete(ctx, 1).Return(dbError).Once()

	useCase := NewReleaseIPUseCase(mockIPRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, ReleaseIPInput{ID: 1})

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockIPRepo.AssertExpectations(t)
}

func TestReleaseIPUseCase_NotFound(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	notFoundErr := errors.NewNotFoundError(999, "ip")
	mockIPRepo.EXPECT().FindByID(ctx, 999).Return(nil, notFoundErr).Once()

	useCase := NewReleaseIPUseCase(mockIPRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, ReleaseIPInput{ID: 999})

	require.Error(t, err)
	require.Nil(t, output)

	notFound := &errors.NotFoundError{}
	require.ErrorAs(t, err, &notFound)
	require.Equal(t, 999, notFound.ID)
	require.Equal(t, "ip", notFound.Resource)

	requireNoAuditEvent(t, rec)

	// Delete must not be attempted when the allocation cannot be read.
	mockIPRepo.AssertExpectations(t)
}

func TestReleaseIPUseCase_FindByIDError(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	dbError := errors.NewInternalError("failed to find ip allocation", nil)
	mockIPRepo.EXPECT().FindByID(ctx, 1).Return(nil, dbError).Once()

	useCase := NewReleaseIPUseCase(mockIPRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, ReleaseIPInput{ID: 1})

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockIPRepo.AssertExpectations(t)
}

func TestReleaseIPUseCase_AuditInsertError(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	auditErr := errors.NewInternalError("failed to insert audit event", nil)
	rec.Repo.FailInsert(auditErr)

	mockIPRepo.EXPECT().FindByID(ctx, 1).Return(newTestIP(1, 4, "192.168.1.10", "server01"), nil).Once()
	mockIPRepo.EXPECT().Delete(ctx, 1).Return(nil).Once()

	useCase := NewReleaseIPUseCase(mockIPRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, ReleaseIPInput{ID: 1})

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, auditErr, err)

	require.Equal(t, 1, rec.Tx.Calls())
	requireNoAuditEvent(t, rec)

	mockIPRepo.AssertExpectations(t)
}
