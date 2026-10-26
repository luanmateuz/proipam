package subnet

import (
	"context"
	"testing"
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCreateSubnetUseCase_Success(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	vlan100 := 100

	networkBlock := &entity.Network{
		ID:             1,
		OrganizationID: 1,
		Network:        "10.0.0.0",
		CIDR:           16,
		Description:    "Test network",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "10.0.1.0",
		CIDR:        24,
		Name:        "Production Subnet",
		Description: "Production environment",
		VlanID:      &vlan100,
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(networkBlock, nil).Once()
	mockSubnetRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "10.0.1.0", 24).Return(false, nil).Once()
	mockSubnetRepo.EXPECT().Create(ctx, mock.AnythingOfType("*entity.Subnet")).Return(nil).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Subnet)

	assert.Equal(t, 1, output.Subnet.NetworkID)
	assert.Equal(t, "Production Subnet", output.Subnet.Name)
	assert.Equal(t, "10.0.1.0", output.Subnet.Network)
	assert.Equal(t, 24, output.Subnet.CIDR)
	assert.Equal(t, &vlan100, output.Subnet.VlanID)
	assert.Equal(t, "Production environment", output.Subnet.Description)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_Success_WithoutVLAN(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	networkBlock := &entity.Network{
		ID:             1,
		OrganizationID: 1,
		Network:        "192.168.0.0",
		CIDR:           16,
		Description:    "Test network",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "192.168.1.0",
		CIDR:        24,
		Name:        "Dev Subnet",
		Description: "Development",
		VlanID:      nil,
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(networkBlock, nil).Once()
	mockSubnetRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "192.168.1.0", 24).Return(false, nil).Once()
	mockSubnetRepo.EXPECT().Create(ctx, mock.AnythingOfType("*entity.Subnet")).Return(nil).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Subnet)

	assert.Equal(t, 1, output.Subnet.NetworkID)
	assert.Equal(t, "Dev Subnet", output.Subnet.Name)
	assert.Nil(t, output.Subnet.VlanID)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_NetworkNotFound(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	input := CreateSubnetInput{
		NetworkID:   999,
		Network:     "10.0.1.0",
		CIDR:        24,
		Name:        "Test Subnet",
		Description: "Test",
		VlanID:      nil,
	}

	notFoundErr := errors.NewNotFoundError(999, "network not found")
	mockNetworkRepo.EXPECT().FindByID(ctx, 999).Return(nil, notFoundErr).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	assert.Equal(t, notFoundErr, err)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_SubnetAlreadyExists(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	networkBlock := &entity.Network{
		ID:             1,
		OrganizationID: 1,
		Network:        "10.0.0.0",
		CIDR:           16,
		Description:    "Test network",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "10.0.1.0",
		CIDR:        24,
		Name:        "Duplicate Subnet",
		Description: "Test",
		VlanID:      nil,
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(networkBlock, nil).Once()
	mockSubnetRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "10.0.1.0", 24).Return(true, nil).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	assert.Contains(t, err.Error(), "already exists")

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_SubnetOutsideNetworkBlock(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	networkBlock := &entity.Network{
		ID:             1,
		OrganizationID: 1,
		Network:        "10.0.0.0",
		CIDR:           16,
		Description:    "Test network",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "192.168.1.0", // Outside 10.0.0.0/16
		CIDR:        24,
		Name:        "Invalid Subnet",
		Description: "Outside network block",
		VlanID:      nil,
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(networkBlock, nil).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_InvalidSubnetCIDR(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	networkBlock := &entity.Network{
		ID:             1,
		OrganizationID: 1,
		Network:        "10.0.0.0",
		CIDR:           24,
		Description:    "Test network",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "10.0.1.0",
		CIDR:        16, // Smaller than network block's /24
		Name:        "Invalid Subnet",
		Description: "Invalid CIDR",
		VlanID:      nil,
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(networkBlock, nil).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_RepositoryCreateError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	networkBlock := &entity.Network{
		ID:             1,
		OrganizationID: 1,
		Network:        "10.0.0.0",
		CIDR:           16,
		Description:    "Test network",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "10.0.1.0",
		CIDR:        24,
		Name:        "Test Subnet",
		Description: "Test",
		VlanID:      nil,
	}

	dbError := errors.NewInternalError("failed to create subnet", nil)

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(networkBlock, nil).Once()
	mockSubnetRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "10.0.1.0", 24).Return(false, nil).Once()
	mockSubnetRepo.EXPECT().Create(ctx, mock.AnythingOfType("*entity.Subnet")).Return(dbError).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	assert.Equal(t, dbError, err)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_ExistsByNetworkCIDRError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	networkBlock := &entity.Network{
		ID:             1,
		OrganizationID: 1,
		Network:        "10.0.0.0",
		CIDR:           16,
		Description:    "Test network",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "10.0.1.0",
		CIDR:        24,
		Name:        "Test Subnet",
		Description: "Test",
		VlanID:      nil,
	}

	dbError := errors.NewInternalError("database error", nil)

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(networkBlock, nil).Once()
	mockSubnetRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "10.0.1.0", 24).Return(false, dbError).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	assert.Equal(t, dbError, err)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_InvalidSubnetName(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	networkBlock := &entity.Network{
		ID:             1,
		OrganizationID: 1,
		Network:        "10.0.0.0",
		CIDR:           16,
		Description:    "Test network",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "10.0.1.0",
		CIDR:        24,
		Name:        "", // Empty name
		Description: "Test",
		VlanID:      nil,
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(networkBlock, nil).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	assert.Contains(t, err.Error(), "name")

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}
