package subnet

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestListSubnetUseCase_Success_AllSubnets(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	vlan100 := 100
	vlan200 := 200

	expectedSubnets := []*entity.Subnet{
		{
			ID:          1,
			NetworkID:   1,
			Name:        "Production Subnet",
			Network:     "192.168.1.0",
			CIDR:        24,
			VlanID:      &vlan100,
			Description: "Production network",
			CreatedAt:   time.Now().Add(-48 * time.Hour),
			UpdatedAt:   time.Now().Add(-24 * time.Hour),
		},
		{
			ID:          2,
			NetworkID:   1,
			Name:        "Development Subnet",
			Network:     "192.168.2.0",
			CIDR:        24,
			VlanID:      &vlan200,
			Description: "Development network",
			CreatedAt:   time.Now().Add(-72 * time.Hour),
			UpdatedAt:   time.Now().Add(-48 * time.Hour),
		},
		{
			ID:          3,
			NetworkID:   2,
			Name:        "Testing Subnet",
			Network:     "10.0.1.0",
			CIDR:        24,
			VlanID:      nil,
			Description: "Testing network",
			CreatedAt:   time.Now().Add(-24 * time.Hour),
			UpdatedAt:   time.Now().Add(-12 * time.Hour),
		},
	}

	input := ListSubnetInput{
		NetworkID: 0,
		Page:      1,
		Limit:     10,
	}

	mockSubnetRepo.EXPECT().FindAllWithPagination(ctx, 10, 0).Return(expectedSubnets, int64(3), nil).Once()
	mockIPRepo.EXPECT().CountByStatusForSubnetIDs(ctx, []int{1, 2, 3}).Return(map[int]ports.IPAllocationCounts{
		1: {Assigned: 10, Reserved: 4},
		3: {Assigned: 1},
	}, nil).Once()

	useCase := NewListSubnetUseCase(mockSubnetRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Subnets)

	require.Len(t, output.Subnets, 3)
	require.Equal(t, 3, output.Total)

	require.Equal(t, 1, output.Subnets[0].Subnet.ID)
	require.Equal(t, "Production Subnet", output.Subnets[0].Subnet.Name)
	require.Equal(t, "192.168.1.0", output.Subnets[0].Subnet.Network)
	require.Equal(t, 24, output.Subnets[0].Subnet.CIDR)
	require.Equal(t, &vlan100, output.Subnets[0].Subnet.VlanID)

	require.Positive(t, output.Subnets[0].TotalIPs)
	require.Positive(t, output.Subnets[0].UsableIPs)

	require.Equal(t, 2, output.Subnets[1].Subnet.ID)
	require.Equal(t, "Development Subnet", output.Subnets[1].Subnet.Name)

	require.Equal(t, 3, output.Subnets[2].Subnet.ID)
	require.Nil(t, output.Subnets[2].Subnet.VlanID)

	require.Equal(t, uint32(256), output.Subnets[0].TotalIPs)
	require.Equal(t, uint32(254), output.Subnets[0].UsableIPs)
	require.Equal(t, uint32(14), output.Subnets[0].AllocatedIPs)
	require.Equal(t, uint32(240), output.Subnets[0].AvailableIPs)
	require.InDelta(t, 5.5118, output.Subnets[0].Utilization, 0.001)

	require.Zero(t, output.Subnets[1].AllocatedIPs)
	require.Zero(t, output.Subnets[1].Utilization)
	require.Equal(t, uint32(254), output.Subnets[1].AvailableIPs)

	require.Equal(t, uint32(1), output.Subnets[2].AllocatedIPs)
	require.Equal(t, uint32(253), output.Subnets[2].AvailableIPs)

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
}

func TestListSubnetUseCase_Success_FilteredByNetworkID(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	vlan100 := 100
	vlan200 := 200

	expectedSubnets := []*entity.Subnet{
		{
			ID:          1,
			NetworkID:   1,
			Name:        "Production Subnet 1",
			Network:     "192.168.1.0",
			CIDR:        24,
			VlanID:      &vlan100,
			Description: "Production network 1",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          2,
			NetworkID:   1,
			Name:        "Production Subnet 2",
			Network:     "192.168.2.0",
			CIDR:        24,
			VlanID:      &vlan200,
			Description: "Production network 2",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	input := ListSubnetInput{
		NetworkID: 1,
		Page:      1,
		Limit:     10,
	}

	mockSubnetRepo.EXPECT().FindByNetworkIDWithPagination(ctx, 1, 10, 0).Return(expectedSubnets, int64(2), nil).Once()
	mockIPRepo.EXPECT().CountByStatusForSubnetIDs(ctx, []int{1, 2}).Return(map[int]ports.IPAllocationCounts{}, nil).Once()

	useCase := NewListSubnetUseCase(mockSubnetRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	require.Len(t, output.Subnets, 2)
	require.Equal(t, 2, output.Total)

	for _, summary := range output.Subnets {
		require.Equal(t, 1, summary.Subnet.NetworkID)
	}

	mockSubnetRepo.AssertExpectations(t)
}

func TestListSubnetUseCase_EmptyList(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	input := ListSubnetInput{
		NetworkID: 0,
		Page:      1,
		Limit:     10,
	}

	mockSubnetRepo.EXPECT().FindAllWithPagination(ctx, 10, 0).Return([]*entity.Subnet{}, int64(0), nil).Once()

	useCase := NewListSubnetUseCase(mockSubnetRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Subnets)

	require.Empty(t, output.Subnets)
	require.Equal(t, 0, output.Total)
	require.Empty(t, output.Subnets)

	mockSubnetRepo.AssertExpectations(t)
}

func TestListSubnetUseCase_RepositoryError(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	input := ListSubnetInput{
		NetworkID: 0,
		Page:      1,
		Limit:     10,
	}

	dbError := errors.NewInternalError("failed to list subnets", nil)
	mockSubnetRepo.EXPECT().FindAllWithPagination(ctx, 10, 0).Return(nil, int64(0), dbError).Once()

	useCase := NewListSubnetUseCase(mockSubnetRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, dbError, err)
	require.Contains(t, err.Error(), "failed to list subnets")

	mockSubnetRepo.AssertExpectations(t)
}

func TestListSubnetUseCase_SingleSubnet(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	vlan300 := 300
	expectedSubnets := []*entity.Subnet{
		{
			ID:          1,
			NetworkID:   1,
			Name:        "Single Subnet",
			Network:     "172.16.0.0",
			CIDR:        16,
			VlanID:      &vlan300,
			Description: "Only subnet",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	input := ListSubnetInput{
		NetworkID: 0,
		Page:      1,
		Limit:     10,
	}

	mockSubnetRepo.EXPECT().FindAllWithPagination(ctx, 10, 0).Return(expectedSubnets, int64(1), nil).Once()
	mockIPRepo.EXPECT().CountByStatusForSubnetIDs(ctx, []int{1}).Return(map[int]ports.IPAllocationCounts{}, nil).Once()

	useCase := NewListSubnetUseCase(mockSubnetRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	require.Len(t, output.Subnets, 1)
	require.Equal(t, 1, output.Total)
	require.Equal(t, 1, output.Subnets[0].Subnet.ID)
	require.Equal(t, "Single Subnet", output.Subnets[0].Subnet.Name)

	mockSubnetRepo.AssertExpectations(t)
}

func TestListSubnetUseCase_DefaultValues(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	expectedSubnets := []*entity.Subnet{
		{
			ID:          1,
			NetworkID:   1,
			Name:        "Test Subnet",
			Network:     "192.168.1.0",
			CIDR:        24,
			VlanID:      nil,
			Description: "Test",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	// Invalid page and limit should be normalized to defaults
	input := ListSubnetInput{
		NetworkID: 0,
		Page:      0,
		Limit:     -10,
	}

	// Expect default values: page=1 (offset=0), limit=10
	mockSubnetRepo.EXPECT().FindAllWithPagination(ctx, 10, 0).Return(expectedSubnets, int64(1), nil).Once()
	mockIPRepo.EXPECT().CountByStatusForSubnetIDs(ctx, []int{1}).Return(map[int]ports.IPAllocationCounts{}, nil).Once()

	useCase := NewListSubnetUseCase(mockSubnetRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	require.Len(t, output.Subnets, 1)
	require.Equal(t, 1, output.Total)

	mockSubnetRepo.AssertExpectations(t)
}

func TestListSubnetUseCase_MaxLimit(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	// Try to set limit to 200 (above max of 100)
	input := ListSubnetInput{
		NetworkID: 0,
		Page:      1,
		Limit:     200, // Should be capped to 10 (default)
	}

	// Limit should be normalized to 10 (invalid value)
	mockSubnetRepo.EXPECT().FindAllWithPagination(ctx, 10, 0).Return([]*entity.Subnet{}, int64(0), nil).Once()

	useCase := NewListSubnetUseCase(mockSubnetRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	mockSubnetRepo.AssertExpectations(t)
}

func TestListSubnetUseCase_WithPagination_FirstPage(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	vlan100 := 100
	vlan200 := 200

	firstPageSubnets := []*entity.Subnet{
		{
			ID:          1,
			NetworkID:   1,
			Name:        "Subnet 1",
			Network:     "192.168.1.0",
			CIDR:        24,
			VlanID:      &vlan100,
			Description: "First subnet",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          2,
			NetworkID:   1,
			Name:        "Subnet 2",
			Network:     "192.168.2.0",
			CIDR:        24,
			VlanID:      &vlan200,
			Description: "Second subnet",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	input := ListSubnetInput{
		NetworkID: 0,
		Page:      1,
		Limit:     2,
	}

	mockSubnetRepo.EXPECT().FindAllWithPagination(ctx, 2, 0).Return(firstPageSubnets, int64(5), nil).Once()
	mockIPRepo.EXPECT().CountByStatusForSubnetIDs(ctx, []int{1, 2}).Return(map[int]ports.IPAllocationCounts{}, nil).Once()

	useCase := NewListSubnetUseCase(mockSubnetRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	require.Len(t, output.Subnets, 2)
	require.Equal(t, 5, output.Total)
	require.Equal(t, 1, output.Subnets[0].Subnet.ID)
	require.Equal(t, 2, output.Subnets[1].Subnet.ID)

	mockSubnetRepo.AssertExpectations(t)
}

func TestListSubnetUseCase_WithPagination_SecondPage(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	vlan300 := 300
	vlan400 := 400

	secondPageSubnets := []*entity.Subnet{
		{
			ID:          3,
			NetworkID:   1,
			Name:        "Subnet 3",
			Network:     "192.168.3.0",
			CIDR:        24,
			VlanID:      &vlan300,
			Description: "Third subnet",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          4,
			NetworkID:   2,
			Name:        "Subnet 4",
			Network:     "192.168.4.0",
			CIDR:        24,
			VlanID:      &vlan400,
			Description: "Fourth subnet",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	input := ListSubnetInput{
		NetworkID: 0,
		Page:      2,
		Limit:     2,
	}

	// Page 2, limit 2 = offset 2
	mockSubnetRepo.EXPECT().FindAllWithPagination(ctx, 2, 2).Return(secondPageSubnets, int64(5), nil).Once()
	mockIPRepo.EXPECT().CountByStatusForSubnetIDs(ctx, []int{3, 4}).Return(map[int]ports.IPAllocationCounts{}, nil).Once()

	useCase := NewListSubnetUseCase(mockSubnetRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	require.Len(t, output.Subnets, 2)
	require.Equal(t, 5, output.Total)
	require.Equal(t, 3, output.Subnets[0].Subnet.ID)
	require.Equal(t, 4, output.Subnets[1].Subnet.ID)

	mockSubnetRepo.AssertExpectations(t)
}

func TestListSubnetUseCase_FilteredByNetworkID_EmptyResult(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	input := ListSubnetInput{
		NetworkID: 999,
		Page:      1,
		Limit:     10,
	}

	mockSubnetRepo.EXPECT().FindByNetworkIDWithPagination(ctx, 999, 10, 0).Return([]*entity.Subnet{}, int64(0), nil).Once()

	useCase := NewListSubnetUseCase(mockSubnetRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	require.Empty(t, output.Subnets)
	require.Equal(t, 0, output.Total)

	mockSubnetRepo.AssertExpectations(t)
}

func TestListSubnetUseCase_ValidLimit50(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	input := ListSubnetInput{
		NetworkID: 0,
		Page:      1,
		Limit:     50,
	}

	mockSubnetRepo.EXPECT().FindAllWithPagination(ctx, 50, 0).Return([]*entity.Subnet{}, int64(0), nil).Once()

	useCase := NewListSubnetUseCase(mockSubnetRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	mockSubnetRepo.AssertExpectations(t)
}

func TestListSubnetUseCase_FindByNetworkIDError(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	dbError := errors.NewInternalError("failed to list subnets by network", nil)
	mockSubnetRepo.EXPECT().FindByNetworkIDWithPagination(ctx, 1, 10, 0).Return(nil, int64(0), dbError).Once()

	useCase := NewListSubnetUseCase(mockSubnetRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, ListSubnetInput{NetworkID: 1, Page: 1, Limit: 10})

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
}

func TestListSubnetUseCase_CountAllocationsError(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	subnets := []*entity.Subnet{
		newTestSubnet(1, "192.168.1.0", 24),
		newTestSubnet(2, "192.168.2.0", 24),
	}

	dbError := errors.NewInternalError("failed to count ip allocations", nil)
	mockSubnetRepo.EXPECT().FindAllWithPagination(ctx, 10, 0).Return(subnets, int64(2), nil).Once()
	mockIPRepo.EXPECT().CountByStatusForSubnetIDs(ctx, []int{1, 2}).Return(nil, dbError).Once()

	useCase := NewListSubnetUseCase(mockSubnetRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, ListSubnetInput{Page: 1, Limit: 10})

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
}
