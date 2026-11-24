package network

import (
	"context"
	stderr "errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestCreateNetworkUseCase_Success(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	input := CreateNetworkInput{
		OrganizationID: 1,
		Network:        "172.10.0.0",
		CIDR:           16,
		Description:    "Test Network",
		Tags:           []string{"test", "homelab"},
	}

	mockOrgRepo.EXPECT().Exists(ctx, 1).Return(true, nil).Once()
	mockNetworkRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "172.10.0.0", 16).Return(false, nil).Once()
	mockNetworkRepo.EXPECT().FindByOrganizationID(ctx, 1).Return([]*entity.Network{}, nil).Once()
	mockNetworkRepo.EXPECT().Create(ctx, mock.MatchedBy(func(n *entity.Network) bool {
		return n.OrganizationID == 1 &&
			n.Network == "172.10.0.0" &&
			n.CIDR == 16 &&
			n.Description == "Test Network" &&
			len(n.Tags) == 2
	})).Return(nil).Once()

	useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Network)

	require.Equal(t, input.OrganizationID, output.Network.OrganizationID)
	require.Equal(t, input.Network, output.Network.Network)
	require.Equal(t, input.CIDR, output.Network.CIDR)
	require.Equal(t, input.Description, output.Network.Description)
	require.Equal(t, input.Tags, output.Network.Tags)

	mockOrgRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestCreateNetworkUseCase_Error(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	input := CreateNetworkInput{
		OrganizationID: 1,
		Network:        "172.10.0.0",
		CIDR:           16,
		Description:    "Test network",
		Tags:           []string{"test"},
	}

	dbError := errors.NewInternalError("failed to create network", nil)
	mockOrgRepo.EXPECT().Exists(ctx, 1).Return(true, nil).Once()
	mockNetworkRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "172.10.0.0", 16).Return(false, nil).Once()
	mockNetworkRepo.EXPECT().FindByOrganizationID(ctx, 1).Return([]*entity.Network{}, nil).Once()
	mockNetworkRepo.EXPECT().Create(ctx, mock.AnythingOfType("*entity.Network")).Return(dbError).Once()

	useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, dbError, err)

	mockOrgRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestCreateNetworkUseCase_OrganizationExistsError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	input := CreateNetworkInput{
		OrganizationID: 1,
		Network:        "172.10.0.0",
		CIDR:           16,
		Description:    "Test network",
		Tags:           []string{"test"},
	}

	dbError := errors.NewInternalError("failed to check organization", nil)
	mockOrgRepo.EXPECT().Exists(ctx, 1).Return(false, dbError).Once()

	useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, dbError, err)

	mockOrgRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestCreateNetworkUseCase_OrganizationNotFound(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	input := CreateNetworkInput{
		OrganizationID: 999,
		Network:        "172.10.0.0",
		CIDR:           16,
		Description:    "Test Network",
		Tags:           []string{"test", "homelab"},
	}

	notFoundErr := errors.NewNotFoundError(999, "organization")
	mockOrgRepo.EXPECT().Exists(ctx, 999).Return(false, nil).Once()

	useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.Error(t, err, notFoundErr)

	mockOrgRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestCreateNetworkUseCase_ExistsByNetworkCIDRError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	input := CreateNetworkInput{
		OrganizationID: 1,
		Network:        "172.10.0.0",
		CIDR:           16,
		Description:    "Test network",
		Tags:           []string{"test"},
	}

	dbError := errors.NewInternalError("failed to check network exists", nil)
	mockOrgRepo.EXPECT().Exists(ctx, 1).Return(true, nil).Once()
	mockNetworkRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "172.10.0.0", 16).Return(false, dbError).Once()

	useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, dbError, err)

	mockOrgRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestCreateNetworkUseCase_InvalidNetworkData(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	testCases := []struct {
		name  string
		input CreateNetworkInput
	}{
		{
			name: "Invalid IP Address",
			input: CreateNetworkInput{
				OrganizationID: 1,
				Network:        "999.999.999.999",
				CIDR:           24,
				Description:    "Test",
			},
		},
		{
			name: "Invalid CIDR",
			input: CreateNetworkInput{
				OrganizationID: 1,
				Network:        "172.10.0.0",
				CIDR:           33,
				Description:    "Test",
			},
		},
		{
			name: "Network not aligned to CIDR",
			input: CreateNetworkInput{
				OrganizationID: 1,
				Network:        "192.168.1.5",
				CIDR:           24,
				Description:    "Test",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockOrgRepo.EXPECT().Exists(ctx, 1).Return(true, nil).Once()

			useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo)

			output, err := useCase.Execute(ctx, tc.input)

			require.Error(t, err)
			require.Nil(t, output)

			mockOrgRepo.AssertExpectations(t)
		})
	}
}

func TestCreateNetworkUseCase_NetworkAlreadyExists(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	input := CreateNetworkInput{
		OrganizationID: 1,
		Network:        "10.0.0.0",
		CIDR:           8,
		Description:    "Duplicate Netowork",
		Tags:           []string{"test"},
	}

	mockOrgRepo.EXPECT().Exists(ctx, 1).Return(true, nil).Once()
	mockNetworkRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "10.0.0.0", 8).Return(true, nil).Once()

	useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	conflictErr := &errors.ConflictError{}
	ok := stderr.As(err, &conflictErr)
	require.True(t, ok, "expected ConflictError")
	require.Equal(t, conflictErr, err)

	mockOrgRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestCreateNetworkUseCase_DiferrentOrganizationsSameNetwork(t *testing.T) {}

func TestCreateNetworkUseCase_OverlappingBlockIsRejected(t *testing.T) {
	testCases := []struct {
		name    string
		network string
		cidr    int
	}{
		{"contained in an existing block", "10.1.0.0", 16},
		{"containing an existing block", "10.0.0.0", 8},
		{"same address with a longer prefix", "10.0.0.0", 12},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
			mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
			ctx := context.Background()

			existing := []*entity.Network{
				{ID: 5, OrganizationID: 1, Network: "10.0.0.0", CIDR: 10},
			}

			input := CreateNetworkInput{
				OrganizationID: 1,
				Network:        tc.network,
				CIDR:           tc.cidr,
				Description:    "Overlapping block",
			}

			mockOrgRepo.EXPECT().Exists(ctx, 1).Return(true, nil).Once()
			mockNetworkRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, tc.network, tc.cidr).Return(false, nil).Once()
			mockNetworkRepo.EXPECT().FindByOrganizationID(ctx, 1).Return(existing, nil).Once()

			useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo)

			output, err := useCase.Execute(ctx, input)

			require.Error(t, err)
			require.Nil(t, output)

			coreRuleErr := &errors.CoreRuleError{}
			require.ErrorAs(t, err, &coreRuleErr)
			require.Equal(t, "network_overlap", coreRuleErr.Rule)
			require.Contains(t, err.Error(), "10.0.0.0/10")

			mockNetworkRepo.AssertExpectations(t)
			mockOrgRepo.AssertExpectations(t)
		})
	}
}

func TestCreateNetworkUseCase_OverlapIsScopedToTheOrganization(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	input := CreateNetworkInput{
		OrganizationID: 2,
		Network:        "10.0.0.0",
		CIDR:           8,
		Description:    "Same range, other tenant",
	}

	mockOrgRepo.EXPECT().Exists(ctx, 2).Return(true, nil).Once()
	mockNetworkRepo.EXPECT().ExistsByNetworkCIDR(ctx, 2, "10.0.0.0", 8).Return(false, nil).Once()
	mockNetworkRepo.EXPECT().FindByOrganizationID(ctx, 2).Return([]*entity.Network{}, nil).Once()
	mockNetworkRepo.EXPECT().Create(ctx, mock.AnythingOfType("*entity.Network")).Return(nil).Once()

	useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.Equal(t, 2, output.Network.OrganizationID)

	mockNetworkRepo.AssertExpectations(t)
	mockOrgRepo.AssertExpectations(t)
}

func TestCreateNetworkUseCase_SiblingLookupError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	input := CreateNetworkInput{
		OrganizationID: 1,
		Network:        "172.10.0.0",
		CIDR:           16,
		Description:    "Test network",
	}

	dbError := errors.NewInternalError("failed to find network blocks by organization", nil)

	mockOrgRepo.EXPECT().Exists(ctx, 1).Return(true, nil).Once()
	mockNetworkRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "172.10.0.0", 16).Return(false, nil).Once()
	mockNetworkRepo.EXPECT().FindByOrganizationID(ctx, 1).Return(nil, dbError).Once()

	useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	mockNetworkRepo.AssertExpectations(t)
	mockOrgRepo.AssertExpectations(t)
}
