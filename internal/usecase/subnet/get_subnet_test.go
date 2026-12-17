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

func TestGetSubnetUseCase_Success(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	vlanID := 100
	expectedSubnet := &entity.Subnet{
		ID:          1,
		NetworkID:   1,
		Name:        "Production Subnet",
		Network:     "192.168.1.0",
		CIDR:        24,
		VlanID:      &vlanID,
		Description: "Production network subnet",
		CreatedAt:   time.Now().Add(-24 * time.Hour),
		UpdatedAt:   time.Now(),
	}

	expectedNetwork := &entity.Network{
		ID:             1,
		OrganizationID: 1,
		Network:        "192.168.0.0",
		CIDR:           16,
		Description:    "Main network block",
		Tags:           []string{"production"},
		CreatedAt:      time.Now().Add(-48 * time.Hour),
		UpdatedAt:      time.Now().Add(-24 * time.Hour),
	}

	input := GetSubnetInput{
		ID: 1,
	}

	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(expectedSubnet, nil).Once()
	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(expectedNetwork, nil).Once()
	mockIPRepo.EXPECT().CountByStatusForSubnetIDs(ctx, []int{1}).Return(map[int]ports.IPAllocationCounts{1: {Assigned: 3, Reserved: 2}}, nil).Once()

	useCase := NewGetSubnetUseCase(mockSubnetRepo, mockNetworkRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Subnet)
	require.NotNil(t, output.Network)
	require.NotNil(t, output.Statistics)

	require.Equal(t, expectedSubnet.ID, output.Subnet.ID)
	require.Equal(t, expectedSubnet.NetworkID, output.Subnet.NetworkID)
	require.Equal(t, expectedSubnet.Name, output.Subnet.Name)
	require.Equal(t, expectedSubnet.Network, output.Subnet.Network)
	require.Equal(t, expectedSubnet.CIDR, output.Subnet.CIDR)
	require.Equal(t, expectedSubnet.VlanID, output.Subnet.VlanID)
	require.Equal(t, expectedSubnet.Description, output.Subnet.Description)

	require.Equal(t, expectedNetwork.ID, output.Network.ID)
	require.Equal(t, expectedNetwork.Network, output.Network.Network)
	require.Equal(t, expectedNetwork.CIDR, output.Network.CIDR)

	require.Positive(t, output.Statistics.TotalIPs)
	require.Positive(t, output.Statistics.UsableIPs)
	require.Equal(t, "192.168.1.0", output.Statistics.NetworkAddress)
	require.Equal(t, "192.168.1.255", output.Statistics.BroadcastAddress)
	require.Equal(t, "192.168.1.1", output.Statistics.FirstUsableIP)
	require.Equal(t, "192.168.1.254", output.Statistics.LastUsableIP)

	require.Equal(t, uint32(256), output.Statistics.TotalIPs)
	require.Equal(t, uint32(254), output.Statistics.UsableIPs)
	require.Equal(t, uint32(3), output.Statistics.AssignedIPs)
	require.Equal(t, uint32(2), output.Statistics.ReservedIPs)
	require.Equal(t, uint32(5), output.Statistics.AllocatedIPs)
	require.Equal(t, uint32(249), output.Statistics.AvailableIPs)
	require.InDelta(t, 1.9685, output.Statistics.Utilization, 0.01)

	mockSubnetRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
}

func TestGetSubnetUseCase_SubnetNotFound(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	input := GetSubnetInput{
		ID: 999,
	}

	notFoundErr := errors.NewNotFoundError(input.ID, "subnet")
	mockSubnetRepo.EXPECT().FindByID(ctx, input.ID).Return(nil, notFoundErr).Once()

	useCase := NewGetSubnetUseCase(mockSubnetRepo, mockNetworkRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, notFoundErr, err)
	require.Contains(t, err.Error(), "not found")

	mockSubnetRepo.AssertExpectations(t)
}

func TestGetSubnetUseCase_NetworkNotFound(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	expectedSubnet := &entity.Subnet{
		ID:          1,
		NetworkID:   999,
		Name:        "Orphaned Subnet",
		Network:     "192.168.1.0",
		CIDR:        24,
		VlanID:      nil,
		Description: "Subnet without network",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	input := GetSubnetInput{
		ID: 1,
	}

	notFoundErr := errors.NewNotFoundError(999, "network")
	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(expectedSubnet, nil).Once()
	mockNetworkRepo.EXPECT().FindByID(ctx, 999).Return(nil, notFoundErr).Once()

	useCase := NewGetSubnetUseCase(mockSubnetRepo, mockNetworkRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, notFoundErr, err)
	require.Contains(t, err.Error(), "not found")

	mockSubnetRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestGetSubnetUseCase_SubnetRepositoryError(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	input := GetSubnetInput{
		ID: 1,
	}

	dbError := errors.NewInternalError("database connection failed", nil)
	mockSubnetRepo.EXPECT().FindByID(ctx, input.ID).Return(nil, dbError).Once()

	useCase := NewGetSubnetUseCase(mockSubnetRepo, mockNetworkRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, dbError, err)
	require.Contains(t, err.Error(), "database connection failed")

	mockSubnetRepo.AssertExpectations(t)
}

func TestGetSubnetUseCase_NetworkRepositoryError(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	expectedSubnet := &entity.Subnet{
		ID:          1,
		NetworkID:   1,
		Name:        "Production Subnet",
		Network:     "192.168.1.0",
		CIDR:        24,
		VlanID:      nil,
		Description: "Production network subnet",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	input := GetSubnetInput{
		ID: 1,
	}

	dbError := errors.NewInternalError("network database error", nil)
	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(expectedSubnet, nil).Once()
	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(nil, dbError).Once()

	useCase := NewGetSubnetUseCase(mockSubnetRepo, mockNetworkRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, dbError, err)

	mockSubnetRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestGetSubnetUseCase_SubnetWithoutVLAN(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	expectedSubnet := &entity.Subnet{
		ID:          2,
		NetworkID:   1,
		Name:        "No VLAN Subnet",
		Network:     "192.168.2.0",
		CIDR:        24,
		VlanID:      nil,
		Description: "Subnet without VLAN",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	expectedNetwork := &entity.Network{
		ID:             1,
		OrganizationID: 1,
		Network:        "192.168.0.0",
		CIDR:           16,
		Description:    "Main network",
		Tags:           []string{},
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	input := GetSubnetInput{
		ID: 2,
	}

	mockSubnetRepo.EXPECT().FindByID(ctx, 2).Return(expectedSubnet, nil).Once()
	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(expectedNetwork, nil).Once()
	mockIPRepo.EXPECT().CountByStatusForSubnetIDs(ctx, []int{2}).Return(map[int]ports.IPAllocationCounts{}, nil).Once()

	useCase := NewGetSubnetUseCase(mockSubnetRepo, mockNetworkRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	require.Nil(t, output.Subnet.VlanID)

	mockSubnetRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestGetSubnetUseCase_DifferentCIDRSizes(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	testCases := []struct {
		name            string
		cidr            int
		expectedTotalIP uint32
		expectedUsable  uint32
	}{
		{"CIDR /30 (4 IPs)", 30, 4, 2},
		{"CIDR /29 (8 IPs)", 29, 8, 6},
		{"CIDR /28 (16 IPs)", 28, 16, 14},
		{"CIDR /27 (32 IPs)", 27, 32, 30},
		{"CIDR /26 (64 IPs)", 26, 64, 62},
		{"CIDR /25 (128 IPs)", 25, 128, 126},
		{"CIDR /24 (256 IPs)", 24, 256, 254},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			subnet := &entity.Subnet{
				ID:          1,
				NetworkID:   1,
				Name:        tc.name,
				Network:     "192.168.1.0",
				CIDR:        tc.cidr,
				VlanID:      nil,
				Description: "Test subnet",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			}

			network := &entity.Network{
				ID:             1,
				OrganizationID: 1,
				Network:        "192.168.0.0",
				CIDR:           16,
				Description:    "Test network",
				Tags:           []string{},
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
			}

			input := GetSubnetInput{ID: 1}

			mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(subnet, nil).Once()
			mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(network, nil).Once()
			mockIPRepo.EXPECT().CountByStatusForSubnetIDs(ctx, []int{1}).Return(map[int]ports.IPAllocationCounts{}, nil).Once()

			useCase := NewGetSubnetUseCase(mockSubnetRepo, mockNetworkRepo, mockIPRepo, calculator)

			output, err := useCase.Execute(ctx, input)

			require.NoError(t, err)
			require.NotNil(t, output)
			require.NotNil(t, output.Statistics)

			require.Equal(t, tc.expectedTotalIP, output.Statistics.TotalIPs, "Total IPs mismatch for "+tc.name)
			require.Equal(t, tc.expectedUsable, output.Statistics.UsableIPs, "Usable IPs mismatch for "+tc.name)

			require.Zero(t, output.Statistics.AllocatedIPs)
			require.Equal(t, tc.expectedUsable, output.Statistics.AvailableIPs)
			require.Zero(t, output.Statistics.Utilization)
		})
	}
}

func TestGetSubnetUseCase_CountAllocationsError(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	subnet := newTestSubnet(1, "192.168.1.0", 24)
	networkBlock := &entity.Network{
		ID:             1,
		OrganizationID: 1,
		Network:        "192.168.0.0",
		CIDR:           16,
		Description:    "Main network",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	dbError := errors.NewInternalError("failed to count ip allocations", nil)
	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(subnet, nil).Once()
	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(networkBlock, nil).Once()
	mockIPRepo.EXPECT().CountByStatusForSubnetIDs(ctx, []int{1}).Return(nil, dbError).Once()

	useCase := NewGetSubnetUseCase(mockSubnetRepo, mockNetworkRepo, mockIPRepo, calculator)

	output, err := useCase.Execute(ctx, GetSubnetInput{ID: 1})

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	mockSubnetRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
}
