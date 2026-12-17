package discovery

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestGetSubnetDiscovery_WithScan(t *testing.T) {
	subnetRepo := mocks.NewSubnetRepositoryMock(t)
	discoveryRepo := mocks.NewDiscoveryRepositoryMock(t)
	registry := NewRegistry()
	ctx := context.Background()

	subnet := testSubnet()
	lastDiscoveredAt := time.Date(2024, 3, 10, 12, 0, 0, 0, time.UTC)

	registry.Begin(1, 6)
	registry.Progress(1, 4, 2)

	subnetRepo.EXPECT().FindByID(ctx, 1).Return(subnet, nil).Once()
	discoveryRepo.EXPECT().SubnetSummary(ctx, 1).Return(ports.DiscoverySummary{
		DiscoveredCount:  6,
		RespondedCount:   3,
		LastDiscoveredAt: &lastDiscoveredAt,
	}, nil).Once()

	output, err := NewGetSubnetDiscoveryUseCase(subnetRepo, discoveryRepo, registry, true).
		Execute(ctx, GetSubnetDiscoveryInput{SubnetID: 1})

	require.NoError(t, err)
	require.Same(t, subnet, output.Subnet)
	require.True(t, output.Enabled)

	require.Equal(t, 6, output.DiscoveredCount)
	require.Equal(t, 3, output.RespondedCount)
	require.Equal(t, &lastDiscoveredAt, output.LastDiscoveredAt)

	require.NotNil(t, output.Scan)
	require.True(t, output.Scan.Running())
	require.Equal(t, 6, output.Scan.TotalAddresses)
	require.Equal(t, 4, output.Scan.DiscoveredCount)
	require.Equal(t, 2, output.Scan.RespondedCount)

	output.Scan.Status = ScanFailed
	require.True(t, registry.Get(1).Running())
}

func TestGetSubnetDiscovery_WithoutScan(t *testing.T) {
	subnetRepo := mocks.NewSubnetRepositoryMock(t)
	discoveryRepo := mocks.NewDiscoveryRepositoryMock(t)
	ctx := context.Background()

	subnetRepo.EXPECT().FindByID(ctx, 1).Return(testSubnet(), nil).Once()
	discoveryRepo.EXPECT().SubnetSummary(ctx, 1).Return(ports.DiscoverySummary{}, nil).Once()

	output, err := NewGetSubnetDiscoveryUseCase(subnetRepo, discoveryRepo, NewRegistry(), true).
		Execute(ctx, GetSubnetDiscoveryInput{SubnetID: 1})

	require.NoError(t, err)
	require.Nil(t, output.Scan)
	require.Zero(t, output.DiscoveredCount)
	require.Zero(t, output.RespondedCount)
	require.Nil(t, output.LastDiscoveredAt)
}

func TestGetSubnetDiscovery_Disabled(t *testing.T) {
	subnetRepo := mocks.NewSubnetRepositoryMock(t)
	discoveryRepo := mocks.NewDiscoveryRepositoryMock(t)
	ctx := context.Background()

	subnetRepo.EXPECT().FindByID(ctx, 1).Return(testSubnet(), nil).Once()
	discoveryRepo.EXPECT().SubnetSummary(ctx, 1).Return(ports.DiscoverySummary{DiscoveredCount: 6, RespondedCount: 1}, nil).Once()

	output, err := NewGetSubnetDiscoveryUseCase(subnetRepo, discoveryRepo, NewRegistry(), false).
		Execute(ctx, GetSubnetDiscoveryInput{SubnetID: 1})

	require.NoError(t, err)
	require.False(t, output.Enabled)
	require.Equal(t, 6, output.DiscoveredCount)
	require.Equal(t, 1, output.RespondedCount)
}

func TestGetSubnetDiscovery_SubnetNotFound(t *testing.T) {
	subnetRepo := mocks.NewSubnetRepositoryMock(t)
	discoveryRepo := mocks.NewDiscoveryRepositoryMock(t)
	ctx := context.Background()

	subnetRepo.EXPECT().FindByID(ctx, 99).Return(nil, errors.NewNotFoundError(99, "subnet")).Once()

	output, err := NewGetSubnetDiscoveryUseCase(subnetRepo, discoveryRepo, NewRegistry(), true).
		Execute(ctx, GetSubnetDiscoveryInput{SubnetID: 99})

	require.Nil(t, output)

	var notFoundErr *errors.NotFoundError
	require.ErrorAs(t, err, &notFoundErr)
	require.Equal(t, 99, notFoundErr.ID)
}

func TestGetSubnetDiscovery_SummaryError(t *testing.T) {
	subnetRepo := mocks.NewSubnetRepositoryMock(t)
	discoveryRepo := mocks.NewDiscoveryRepositoryMock(t)
	ctx := context.Background()

	summaryErr := errors.NewInternalError("query failed", nil)

	subnetRepo.EXPECT().FindByID(ctx, 1).Return(testSubnet(), nil).Once()
	discoveryRepo.EXPECT().SubnetSummary(ctx, 1).Return(ports.DiscoverySummary{}, summaryErr).Once()

	output, err := NewGetSubnetDiscoveryUseCase(subnetRepo, discoveryRepo, NewRegistry(), true).
		Execute(ctx, GetSubnetDiscoveryInput{SubnetID: 1})

	require.Nil(t, output)

	var internalErr *errors.InternalError
	require.ErrorAs(t, err, &internalErr)
	require.Same(t, summaryErr, internalErr)
}
