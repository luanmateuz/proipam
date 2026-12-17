package subnet

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/usecase/audit/audittest"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestDeleteSubnetUseCase_Success(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockDiscoveryRepo := mocks.NewDiscoveryRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	vlan100 := 100
	existing := newTestSubnet(3, "10.0.1.0", 24)
	existing.Name = "Doomed Subnet"
	existing.VlanID = &vlan100

	mockSubnetRepo.EXPECT().FindByID(ctx, 3).Return(existing, nil).Once()
	mockSubnetRepo.EXPECT().CountIPs(ctx, 3).Return(0, nil).Once()
	mockDiscoveryRepo.EXPECT().DeleteBySubnetID(ctx, 3).Return(nil).Once()
	mockSubnetRepo.EXPECT().Delete(ctx, 3).Return(nil).Once()

	useCase := NewDeleteSubnetUseCase(mockSubnetRepo, mockDiscoveryRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, DeleteSubnetInput{SubnetID: 3})

	require.NoError(t, err)
	require.NotNil(t, output)
	require.True(t, output.Success)

	require.Equal(t, 1, rec.Tx.Calls())

	event := requireSingleAuditEvent(t, rec, entity.AuditDelete, entity.AuditSubnet, 3)
	require.Nil(t, event.After)

	before := decodeSubnetSnapshot(t, event.Before)
	require.Equal(t, 3, before.ID)
	require.Equal(t, "Doomed Subnet", before.Name)
	require.Equal(t, "10.0.1.0", before.Network)
	require.Equal(t, 24, before.CIDR)
	require.NotNil(t, before.VlanID)
	require.Equal(t, 100, *before.VlanID)

	mockSubnetRepo.AssertExpectations(t)
}

func TestDeleteSubnetUseCase_SubnetNotFound(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockDiscoveryRepo := mocks.NewDiscoveryRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	notFoundErr := errors.NewNotFoundError(999, "subnet")
	mockSubnetRepo.EXPECT().FindByID(ctx, 999).Return(nil, notFoundErr).Once()

	useCase := NewDeleteSubnetUseCase(mockSubnetRepo, mockDiscoveryRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, DeleteSubnetInput{SubnetID: 999})

	require.Error(t, err)
	require.Nil(t, output)

	notFound := &errors.NotFoundError{}
	require.ErrorAs(t, err, &notFound)
	require.Equal(t, 999, notFound.ID)
	require.Equal(t, "subnet", notFound.Resource)

	requireNoAuditEvent(t, rec)

	mockSubnetRepo.AssertExpectations(t)
}

func TestDeleteSubnetUseCase_FindByIDError(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockDiscoveryRepo := mocks.NewDiscoveryRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	dbError := errors.NewInternalError("failed to find subnet", nil)
	mockSubnetRepo.EXPECT().FindByID(ctx, 3).Return(nil, dbError).Once()

	useCase := NewDeleteSubnetUseCase(mockSubnetRepo, mockDiscoveryRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, DeleteSubnetInput{SubnetID: 3})

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockSubnetRepo.AssertExpectations(t)
}

func TestDeleteSubnetUseCase_DeleteError(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockDiscoveryRepo := mocks.NewDiscoveryRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	dbError := errors.NewInternalError("failed to delete subnet", nil)
	mockSubnetRepo.EXPECT().FindByID(ctx, 3).Return(newTestSubnet(3, "10.0.1.0", 24), nil).Once()
	mockSubnetRepo.EXPECT().CountIPs(ctx, 3).Return(0, nil).Once()
	mockDiscoveryRepo.EXPECT().DeleteBySubnetID(ctx, 3).Return(nil).Once()
	mockSubnetRepo.EXPECT().Delete(ctx, 3).Return(dbError).Once()

	useCase := NewDeleteSubnetUseCase(mockSubnetRepo, mockDiscoveryRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, DeleteSubnetInput{SubnetID: 3})

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockSubnetRepo.AssertExpectations(t)
}

func TestDeleteSubnetUseCase_AuditInsertError(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockDiscoveryRepo := mocks.NewDiscoveryRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	auditErr := errors.NewInternalError("failed to insert audit event", nil)
	rec.Repo.FailInsert(auditErr)

	mockSubnetRepo.EXPECT().FindByID(ctx, 3).Return(newTestSubnet(3, "10.0.1.0", 24), nil).Once()
	mockSubnetRepo.EXPECT().CountIPs(ctx, 3).Return(0, nil).Once()
	mockDiscoveryRepo.EXPECT().DeleteBySubnetID(ctx, 3).Return(nil).Once()
	mockSubnetRepo.EXPECT().Delete(ctx, 3).Return(nil).Once()

	useCase := NewDeleteSubnetUseCase(mockSubnetRepo, mockDiscoveryRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, DeleteSubnetInput{SubnetID: 3})

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, auditErr, err)

	require.Equal(t, 1, rec.Tx.Calls())
	requireNoAuditEvent(t, rec)

	mockSubnetRepo.AssertExpectations(t)
}
