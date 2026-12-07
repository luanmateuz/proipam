package organization

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/usecase/audit/audittest"
	ipamerrors "github.com/luanmateuz/proipam/pkg/errors"
)

func TestDeleteOrganizationUseCase_Success(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := DeleteOrganizationInput{
		ID: 1,
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(newExistingOrganization(), nil).Once()
	mockOrgRepo.EXPECT().CountNetworkBlocks(ctx, 1).Return(int64(0), nil).Once()
	mockOrgRepo.EXPECT().Delete(ctx, 1).Return(nil).Once()

	useCase := NewDeleteOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.True(t, output.Success)

	require.Equal(t, 1, rec.Tx.Calls())

	event := requireSingleAuditEvent(t, rec, entity.AuditDelete, 1)
	require.Empty(t, event.After)

	before := decodeOrganizationSnapshot(t, event.Before)
	require.Equal(t, 1, before.ID)
	require.Equal(t, "Test Organization", before.Name)
	require.Equal(t, "TEST-ORG", before.Code)

	mockOrgRepo.AssertExpectations(t)
}

func TestDeleteOrganizationUseCase_Error(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	dbError := ipamerrors.NewInternalError("failed to delete organization", nil)

	input := DeleteOrganizationInput{
		ID: 1,
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(newExistingOrganization(), nil).Once()
	mockOrgRepo.EXPECT().CountNetworkBlocks(ctx, 1).Return(int64(0), nil).Once()
	mockOrgRepo.EXPECT().Delete(ctx, 1).Return(dbError).Once()

	useCase := NewDeleteOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Contains(t, err.Error(), "failed to delete organization")

	internalErr := &ipamerrors.InternalError{}
	require.ErrorAs(t, err, &internalErr)
	require.Equal(t, dbError, internalErr)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}

func TestDeleteOrganizationUseCase_NotFound(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := DeleteOrganizationInput{
		ID: 1,
	}

	notFoundErr := ipamerrors.NewNotFoundError(1, "organization")

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(nil, notFoundErr).Once()

	useCase := NewDeleteOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Contains(t, err.Error(), "not found")

	notFound := &ipamerrors.NotFoundError{}
	require.ErrorAs(t, err, &notFound)
	require.Equal(t, 1, notFound.ID)
	require.Equal(t, "organization", notFound.Resource)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}

func TestDeleteOrganizationUseCase_FindByIDError(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	dbError := ipamerrors.NewInternalError("failed to find organization", nil)

	input := DeleteOrganizationInput{
		ID: 1,
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(nil, dbError).Once()

	useCase := NewDeleteOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}

func TestDeleteOrganizationUseCase_OrganizationHasNetworkBlocks(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := DeleteOrganizationInput{
		ID: 1,
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(newExistingOrganization(), nil).Once()
	mockOrgRepo.EXPECT().CountNetworkBlocks(ctx, 1).Return(int64(5), nil).Once()

	useCase := NewDeleteOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Contains(t, err.Error(), "cannot delete organization with existing network blocks")

	coreRuleError := &ipamerrors.CoreRuleError{}
	require.ErrorAs(t, err, &coreRuleError)
	require.Equal(t, "organization_has_networks", coreRuleError.Rule)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}

func TestDeleteOrganizationUseCase_CountNetworkBlocksError(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	dbError := ipamerrors.NewInternalError("failed to count network blocks", nil)

	input := DeleteOrganizationInput{
		ID: 1,
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(newExistingOrganization(), nil).Once()
	mockOrgRepo.EXPECT().CountNetworkBlocks(ctx, 1).Return(int64(0), dbError).Once()

	useCase := NewDeleteOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Contains(t, err.Error(), "failed to count network blocks")
	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}

func TestDeleteOrganizationUseCase_AuditInsertError(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	auditErr := ipamerrors.NewInternalError("failed to insert audit event", nil)
	rec.Repo.FailInsert(auditErr)

	input := DeleteOrganizationInput{
		ID: 1,
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(newExistingOrganization(), nil).Once()
	mockOrgRepo.EXPECT().CountNetworkBlocks(ctx, 1).Return(int64(0), nil).Once()
	mockOrgRepo.EXPECT().Delete(ctx, 1).Return(nil).Once()

	useCase := NewDeleteOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.ErrorIs(t, err, auditErr)

	require.Equal(t, 1, rec.Tx.Calls())
	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}
