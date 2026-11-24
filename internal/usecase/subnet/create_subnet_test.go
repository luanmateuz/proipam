package subnet

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/pkg/errors"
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
	mockSubnetRepo.EXPECT().FindByNetworkBlockID(ctx, 1).Return([]*entity.Subnet{}, nil).Once()
	mockSubnetRepo.EXPECT().Create(ctx, mock.AnythingOfType("*entity.Subnet")).Return(nil).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Subnet)

	require.Equal(t, 1, output.Subnet.NetworkID)
	require.Equal(t, "Production Subnet", output.Subnet.Name)
	require.Equal(t, "10.0.1.0", output.Subnet.Network)
	require.Equal(t, 24, output.Subnet.CIDR)
	require.Equal(t, &vlan100, output.Subnet.VlanID)
	require.Equal(t, "Production environment", output.Subnet.Description)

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
	mockSubnetRepo.EXPECT().FindByNetworkBlockID(ctx, 1).Return([]*entity.Subnet{}, nil).Once()
	mockSubnetRepo.EXPECT().Create(ctx, mock.AnythingOfType("*entity.Subnet")).Return(nil).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Subnet)

	require.Equal(t, 1, output.Subnet.NetworkID)
	require.Equal(t, "Dev Subnet", output.Subnet.Name)
	require.Nil(t, output.Subnet.VlanID)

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

	require.Equal(t, notFoundErr, err)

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

	require.Contains(t, err.Error(), "already exists")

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
	mockSubnetRepo.EXPECT().FindByNetworkBlockID(ctx, 1).Return([]*entity.Subnet{}, nil).Once()
	mockSubnetRepo.EXPECT().Create(ctx, mock.AnythingOfType("*entity.Subnet")).Return(dbError).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, dbError, err)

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

	require.Equal(t, dbError, err)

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

	require.Contains(t, err.Error(), "name")

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_OverlappingSubnetIsRejected(t *testing.T) {
	testCases := []struct {
		name    string
		network string
		cidr    int
	}{
		{"contained in an existing subnet", "10.0.1.128", 25},
		{"containing an existing subnet", "10.0.0.0", 23},
		{"same address with a longer prefix", "10.0.1.0", 25},
		{"single address of an existing subnet", "10.0.1.50", 32},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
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

			existing := []*entity.Subnet{
				{ID: 9, NetworkID: 1, Name: "Existing", Network: "10.0.1.0", CIDR: 24},
			}

			input := CreateSubnetInput{
				NetworkID:   1,
				Network:     tc.network,
				CIDR:        tc.cidr,
				Name:        "Overlapping Subnet",
				Description: "Test",
			}

			mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(networkBlock, nil).Once()
			mockSubnetRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, tc.network, tc.cidr).Return(false, nil).Once()
			mockSubnetRepo.EXPECT().FindByNetworkBlockID(ctx, 1).Return(existing, nil).Once()

			useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo)

			output, err := useCase.Execute(ctx, input)

			require.Error(t, err)
			require.Nil(t, output)

			coreRuleErr := &errors.CoreRuleError{}
			require.ErrorAs(t, err, &coreRuleErr)
			require.Equal(t, "subnet_overlap", coreRuleErr.Rule)
			require.Contains(t, err.Error(), "10.0.1.0/24")

			mockNetworkRepo.AssertExpectations(t)
			mockSubnetRepo.AssertExpectations(t)
		})
	}
}

func TestCreateSubnetUseCase_AdjacentSubnetIsAllowed(t *testing.T) {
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

	existing := []*entity.Subnet{
		{ID: 9, NetworkID: 1, Name: "Lower half", Network: "10.0.1.0", CIDR: 25},
	}

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "10.0.1.128",
		CIDR:        25,
		Name:        "Upper half",
		Description: "Test",
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(networkBlock, nil).Once()
	mockSubnetRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "10.0.1.128", 25).Return(false, nil).Once()
	mockSubnetRepo.EXPECT().FindByNetworkBlockID(ctx, 1).Return(existing, nil).Once()
	mockSubnetRepo.EXPECT().Create(ctx, mock.AnythingOfType("*entity.Subnet")).Return(nil).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.Equal(t, "10.0.1.128", output.Subnet.Network)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_SiblingLookupError(t *testing.T) {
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
	}

	dbError := errors.NewInternalError("failed to find subnets by network block", nil)

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(networkBlock, nil).Once()
	mockSubnetRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "10.0.1.0", 24).Return(false, nil).Once()
	mockSubnetRepo.EXPECT().FindByNetworkBlockID(ctx, 1).Return(nil, dbError).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}
