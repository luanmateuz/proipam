package network

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/usecase/audit/audittest"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestDeleteNetwork_Success(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := DeleteNetworkInput{
		ID: 1,
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newExistingNetwork(), nil).Once()
	mockNetworkRepo.EXPECT().CountSubnets(ctx, 1).Return(int64(0), nil).Once()
	mockNetworkRepo.EXPECT().Delete(ctx, 1).Return(nil).Once()

	useCase := NewDeleteNetworkUseCase(mockNetworkRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.True(t, output.Success)

	require.Equal(t, 1, rec.Tx.Calls())

	event := requireSingleAuditEvent(t, rec, entity.AuditDelete, 1)
	require.Empty(t, event.After)

	before := decodeNetworkSnapshot(t, event.Before)
	require.Equal(t, 1, before.ID)
	require.Equal(t, "172.10.0.0", before.Network)
	require.Equal(t, 16, before.CIDR)
	require.Equal(t, "Old Description", before.Description)

	mockNetworkRepo.AssertExpectations(t)
}

func TestDeleteNetwork_Error(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := DeleteNetworkInput{
		ID: 1,
	}

	dbError := errors.NewInternalError("failed to delete network block", nil)

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newExistingNetwork(), nil).Once()
	mockNetworkRepo.EXPECT().CountSubnets(ctx, 1).Return(int64(0), nil).Once()
	mockNetworkRepo.EXPECT().Delete(ctx, 1).Return(dbError).Once()

	useCase := NewDeleteNetworkUseCase(mockNetworkRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockNetworkRepo.AssertExpectations(t)
}

func TestDeleteNetworkUseCase_NetworkNotFound(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := DeleteNetworkInput{
		ID: 999,
	}

	notFoundErr := errors.NewNotFoundError(input.ID, "network")
	mockNetworkRepo.EXPECT().FindByID(ctx, 999).Return(nil, notFoundErr).Once()

	useCase := NewDeleteNetworkUseCase(mockNetworkRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, notFoundErr, err)
	require.Contains(t, err.Error(), "not found")

	notFound := &errors.NotFoundError{}
	require.ErrorAs(t, err, &notFound)
	require.Equal(t, 999, notFound.ID)

	requireNoAuditEvent(t, rec)

	mockNetworkRepo.AssertExpectations(t)
}

func TestDeleteNetworkUseCase_CountSubnetsError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := DeleteNetworkInput{
		ID: 1,
	}

	dbError := errors.NewInternalError("failed to count subnets", nil)
	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newExistingNetwork(), nil).Once()
	mockNetworkRepo.EXPECT().CountSubnets(ctx, 1).Return(int64(0), dbError).Once()

	useCase := NewDeleteNetworkUseCase(mockNetworkRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)
	require.Contains(t, err.Error(), "failed to count subnets")

	requireNoAuditEvent(t, rec)

	mockNetworkRepo.AssertExpectations(t)
}

func TestDeleteNetworkUseCase_NetworkHasSubnets(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := DeleteNetworkInput{
		ID: 1,
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newExistingNetwork(), nil).Once()
	mockNetworkRepo.EXPECT().CountSubnets(ctx, 1).Return(int64(1), nil).Once()

	useCase := NewDeleteNetworkUseCase(mockNetworkRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	coreRuleErr := &errors.CoreRuleError{}
	require.ErrorAs(t, err, &coreRuleErr)
	require.Equal(t, "network_has_subnets", coreRuleErr.Rule)
	require.Contains(t, err.Error(), "cannot delete block with existing subnets")

	requireNoAuditEvent(t, rec)

	mockNetworkRepo.AssertExpectations(t)
}

func TestDeleteNetworkUseCase_AuditInsertError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	auditErr := errors.NewInternalError("failed to insert audit event", nil)
	rec.Repo.FailInsert(auditErr)

	input := DeleteNetworkInput{
		ID: 1,
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newExistingNetwork(), nil).Once()
	mockNetworkRepo.EXPECT().CountSubnets(ctx, 1).Return(int64(0), nil).Once()
	mockNetworkRepo.EXPECT().Delete(ctx, 1).Return(nil).Once()

	useCase := NewDeleteNetworkUseCase(mockNetworkRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.ErrorIs(t, err, auditErr)

	require.Equal(t, 1, rec.Tx.Calls())
	requireNoAuditEvent(t, rec)

	mockNetworkRepo.AssertExpectations(t)
}
