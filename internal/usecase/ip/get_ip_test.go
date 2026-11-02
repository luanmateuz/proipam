package ip

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestGetIPUseCase_Success(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	allocation := newTestIP(10, 1, "192.168.1.50", "server01")
	subnet := newTestSubnet(1, "192.168.1.0", 24)
	networkBlock := newTestNetwork(1)

	mockIPRepo.EXPECT().FindByID(ctx, 10).Return(allocation, nil).Once()
	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(subnet, nil).Once()
	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(networkBlock, nil).Once()

	useCase := NewGetIPUseCase(mockIPRepo, mockSubnetRepo, mockNetworkRepo)

	output, err := useCase.Execute(ctx, GetIPInput{ID: 10})

	require.NoError(t, err)
	require.NotNil(t, output)

	require.NotNil(t, output.IP)
	require.Equal(t, 10, output.IP.ID)
	require.Equal(t, "192.168.1.50", output.IP.IPAddress)
	require.Equal(t, "server01", output.IP.Hostname)

	require.NotNil(t, output.Subnet)
	require.Equal(t, 1, output.Subnet.ID)
	require.Equal(t, "192.168.1.0/24", output.Subnet.GetCIDRNotation())

	require.NotNil(t, output.Network)
	require.Equal(t, 1, output.Network.ID)
	require.Equal(t, "192.168.0.0/16", output.Network.GetCIDRNotation())

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestGetIPUseCase_Error(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	dbError := errors.NewInternalError("failed to find IP allocation", nil)
	mockIPRepo.EXPECT().FindByID(ctx, 10).Return(nil, dbError).Once()

	useCase := NewGetIPUseCase(mockIPRepo, mockSubnetRepo, mockNetworkRepo)

	output, err := useCase.Execute(ctx, GetIPInput{ID: 10})

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	mockIPRepo.AssertExpectations(t)
}

func TestGetIPUseCase_IPNotFound(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	notFoundErr := errors.NewNotFoundError(999, "ip")
	mockIPRepo.EXPECT().FindByID(ctx, 999).Return(nil, notFoundErr).Once()

	useCase := NewGetIPUseCase(mockIPRepo, mockSubnetRepo, mockNetworkRepo)

	output, err := useCase.Execute(ctx, GetIPInput{ID: 999})

	require.Error(t, err)
	require.Nil(t, output)

	notFound := &errors.NotFoundError{}
	require.ErrorAs(t, err, &notFound)
	require.Equal(t, 999, notFound.ID)
	require.Equal(t, "ip", notFound.Resource)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestGetIPUseCase_SubnetNotFound(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	allocation := newTestIP(10, 42, "192.168.1.50", "server01")
	notFoundErr := errors.NewNotFoundError(42, "subnet")

	mockIPRepo.EXPECT().FindByID(ctx, 10).Return(allocation, nil).Once()
	mockSubnetRepo.EXPECT().FindByID(ctx, 42).Return(nil, notFoundErr).Once()

	useCase := NewGetIPUseCase(mockIPRepo, mockSubnetRepo, mockNetworkRepo)

	output, err := useCase.Execute(ctx, GetIPInput{ID: 10})

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, notFoundErr, err)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestGetIPUseCase_NetworkNotFound(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	allocation := newTestIP(10, 1, "192.168.1.50", "server01")
	subnet := newTestSubnet(1, "192.168.1.0", 24)
	subnet.NetworkID = 77
	notFoundErr := errors.NewNotFoundError(77, "network")

	mockIPRepo.EXPECT().FindByID(ctx, 10).Return(allocation, nil).Once()
	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(subnet, nil).Once()
	mockNetworkRepo.EXPECT().FindByID(ctx, 77).Return(nil, notFoundErr).Once()

	useCase := NewGetIPUseCase(mockIPRepo, mockSubnetRepo, mockNetworkRepo)

	output, err := useCase.Execute(ctx, GetIPInput{ID: 10})

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, notFoundErr, err)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}
