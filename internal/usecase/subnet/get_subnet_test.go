package subnet

import (
	"context"
	"testing"
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetSubnetUseCase_Success(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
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

	useCase := NewGetSubnetUseCase(mockSubnetRepo, mockNetworkRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Subnet)
	require.NotNil(t, output.Network)
	require.NotNil(t, output.Statistics)

	assert.Equal(t, expectedSubnet.ID, output.Subnet.ID)
	assert.Equal(t, expectedSubnet.NetworkID, output.Subnet.NetworkID)
	assert.Equal(t, expectedSubnet.Name, output.Subnet.Name)
	assert.Equal(t, expectedSubnet.Network, output.Subnet.Network)
	assert.Equal(t, expectedSubnet.CIDR, output.Subnet.CIDR)
	assert.Equal(t, expectedSubnet.VlanID, output.Subnet.VlanID)
	assert.Equal(t, expectedSubnet.Description, output.Subnet.Description)

	assert.Equal(t, expectedNetwork.ID, output.Network.ID)
	assert.Equal(t, expectedNetwork.Network, output.Network.Network)
	assert.Equal(t, expectedNetwork.CIDR, output.Network.CIDR)

	assert.Greater(t, output.Statistics.TotalIPs, uint32(0))
	assert.Greater(t, output.Statistics.UsableIPs, uint32(0))
	assert.Equal(t, "192.168.1.0", output.Statistics.NetworkAddress)
	assert.Equal(t, "192.168.1.255", output.Statistics.BroadcastAddress)
	assert.Equal(t, "192.168.1.1", output.Statistics.FirstUsableIP)
	assert.Equal(t, "192.168.1.254", output.Statistics.LastUsableIP)

	mockSubnetRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestGetSubnetUseCase_SubnetNotFound(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	input := GetSubnetInput{
		ID: 999,
	}

	notFoundErr := errors.NewNotFoundError(input.ID, "subnet")
	mockSubnetRepo.EXPECT().FindByID(ctx, input.ID).Return(nil, notFoundErr).Once()

	useCase := NewGetSubnetUseCase(mockSubnetRepo, mockNetworkRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	assert.Equal(t, notFoundErr, err)
	assert.Contains(t, err.Error(), "not found")

	mockSubnetRepo.AssertExpectations(t)
}

func TestGetSubnetUseCase_NetworkNotFound(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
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

	useCase := NewGetSubnetUseCase(mockSubnetRepo, mockNetworkRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	assert.Equal(t, notFoundErr, err)
	assert.Contains(t, err.Error(), "not found")

	mockSubnetRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestGetSubnetUseCase_SubnetRepositoryError(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	input := GetSubnetInput{
		ID: 1,
	}

	dbError := errors.NewInternalError("database connection failed", nil)
	mockSubnetRepo.EXPECT().FindByID(ctx, input.ID).Return(nil, dbError).Once()

	useCase := NewGetSubnetUseCase(mockSubnetRepo, mockNetworkRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	assert.Equal(t, dbError, err)
	assert.Contains(t, err.Error(), "database connection failed")

	mockSubnetRepo.AssertExpectations(t)
}

func TestGetSubnetUseCase_NetworkRepositoryError(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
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

	useCase := NewGetSubnetUseCase(mockSubnetRepo, mockNetworkRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	assert.Equal(t, dbError, err)

	mockSubnetRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestGetSubnetUseCase_SubnetWithoutVLAN(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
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

	useCase := NewGetSubnetUseCase(mockSubnetRepo, mockNetworkRepo, calculator)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	assert.Nil(t, output.Subnet.VlanID)

	mockSubnetRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestGetSubnetUseCase_DifferentCIDRSizes(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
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

			useCase := NewGetSubnetUseCase(mockSubnetRepo, mockNetworkRepo, calculator)

			output, err := useCase.Execute(ctx, input)

			require.NoError(t, err)
			require.NotNil(t, output)
			require.NotNil(t, output.Statistics)

			assert.Equal(t, tc.expectedTotalIP, output.Statistics.TotalIPs, "Total IPs mismatch for "+tc.name)
			assert.Equal(t, tc.expectedUsable, output.Statistics.UsableIPs, "Usable IPs mismatch for "+tc.name)
		})
	}
}
