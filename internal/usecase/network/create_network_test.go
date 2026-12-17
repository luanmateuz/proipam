package network

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/usecase/audit/audittest"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestCreateNetworkUseCase_Success(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	rec := audittest.New()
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
	})).Run(func(_ context.Context, n *entity.Network) {
		// Simulate the ID assigned by the database.
		n.ID = 10
	}).Return(nil).Once()

	useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Network)

	require.Equal(t, 10, output.Network.ID)
	require.Equal(t, input.OrganizationID, output.Network.OrganizationID)
	require.Equal(t, input.Network, output.Network.Network)
	require.Equal(t, input.CIDR, output.Network.CIDR)
	require.Equal(t, input.Description, output.Network.Description)
	require.Equal(t, input.Tags, output.Network.Tags)

	require.Equal(t, 1, rec.Tx.Calls())

	event := requireSingleAuditEvent(t, rec, entity.AuditCreate, 10)
	require.Empty(t, event.Before)

	after := decodeNetworkSnapshot(t, event.After)
	require.Equal(t, 10, after.ID)
	require.Equal(t, 1, after.OrganizationID)
	require.Equal(t, "172.10.0.0", after.Network)
	require.Equal(t, 16, after.CIDR)
	require.Equal(t, []string{"test", "homelab"}, after.Tags)

	mockNetworkRepo.AssertExpectations(t)
	mockOrgRepo.AssertExpectations(t)
}

func TestCreateNetworkUseCase_Error(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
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
	mockNetworkRepo.EXPECT().Create(ctx, mock.MatchedBy(func(n *entity.Network) bool {
		return n.OrganizationID == 1 && n.Network == "172.10.0.0" && n.CIDR == 16
	})).Return(dbError).Once()

	useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestCreateNetworkUseCase_OrganizationExistsError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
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

	useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestCreateNetworkUseCase_OrganizationNotFound(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateNetworkInput{
		OrganizationID: 999,
		Network:        "172.10.0.0",
		CIDR:           16,
		Description:    "Test Network",
		Tags:           []string{"test", "homelab"},
	}

	mockOrgRepo.EXPECT().Exists(ctx, 999).Return(false, nil).Once()

	useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	notFoundErr := &errors.NotFoundError{}
	require.ErrorAs(t, err, &notFoundErr)
	require.Equal(t, 999, notFoundErr.ID)
	require.Equal(t, "organization", notFoundErr.Resource)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestCreateNetworkUseCase_ExistsByNetworkCIDRError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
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

	useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestCreateNetworkUseCase_InvalidNetworkData(t *testing.T) {
	testCases := []struct {
		name          string
		input         CreateNetworkInput
		expectedField string
	}{
		{
			name: "Invalid IP Address",
			input: CreateNetworkInput{
				OrganizationID: 1,
				Network:        "999.999.999.999",
				CIDR:           24,
				Description:    "Test",
			},
			expectedField: "network",
		},
		{
			name: "Invalid CIDR",
			input: CreateNetworkInput{
				OrganizationID: 1,
				Network:        "172.10.0.0",
				CIDR:           33,
				Description:    "Test",
			},
			expectedField: "cidr",
		},
		{
			name: "Network not aligned to CIDR",
			input: CreateNetworkInput{
				OrganizationID: 1,
				Network:        "192.168.1.5",
				CIDR:           24,
				Description:    "Test",
			},
			expectedField: "network",
		},
		{
			name: "Description too long",
			input: CreateNetworkInput{
				OrganizationID: 1,
				Network:        "172.10.0.0",
				CIDR:           16,
				Description:    strings.Repeat("d", 257),
			},
			expectedField: "description",
		},
		{
			name: "Too many tags",
			input: CreateNetworkInput{
				OrganizationID: 1,
				Network:        "172.10.0.0",
				CIDR:           16,
				Tags:           []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11"},
			},
			expectedField: "tags",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
			mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
			rec := audittest.New()
			ctx := context.Background()

			mockOrgRepo.EXPECT().Exists(ctx, 1).Return(true, nil).Once()

			useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo, rec.Recorder)

			output, err := useCase.Execute(ctx, tc.input)

			require.Error(t, err)
			require.Nil(t, output)

			validationErr := &errors.ValidationError{}
			require.ErrorAs(t, err, &validationErr)
			require.Equal(t, tc.expectedField, validationErr.Field)

			requireNoAuditEvent(t, rec)

			mockOrgRepo.AssertExpectations(t)
			mockNetworkRepo.AssertExpectations(t)
		})
	}
}

func TestCreateNetworkUseCase_NetworkAlreadyExists(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateNetworkInput{
		OrganizationID: 1,
		Network:        "10.0.0.0",
		CIDR:           8,
		Description:    "Duplicate Network",
		Tags:           []string{"test"},
	}

	mockOrgRepo.EXPECT().Exists(ctx, 1).Return(true, nil).Once()
	mockNetworkRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "10.0.0.0", 8).Return(true, nil).Once()

	useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	conflictErr := &errors.ConflictError{}
	require.ErrorAs(t, err, &conflictErr)
	require.Equal(t, "network", conflictErr.Resource)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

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
			rec := audittest.New()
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

			useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo, rec.Recorder)

			output, err := useCase.Execute(ctx, input)

			require.Error(t, err)
			require.Nil(t, output)

			coreRuleErr := &errors.CoreRuleError{}
			require.ErrorAs(t, err, &coreRuleErr)
			require.Equal(t, "network_overlap", coreRuleErr.Rule)
			require.Contains(t, err.Error(), "10.0.0.0/10")

			requireNoAuditEvent(t, rec)

			mockOrgRepo.AssertExpectations(t)
			mockNetworkRepo.AssertExpectations(t)
		})
	}
}

func TestCreateNetworkUseCase_NonOverlappingSiblingIsAccepted(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	siblings := []*entity.Network{
		{ID: 5, OrganizationID: 1, Network: "10.0.0.0", CIDR: 16},
	}

	input := CreateNetworkInput{
		OrganizationID: 1,
		Network:        "10.1.0.0",
		CIDR:           16,
		Description:    "Adjacent block",
	}

	mockOrgRepo.EXPECT().Exists(ctx, 1).Return(true, nil).Once()
	mockNetworkRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "10.1.0.0", 16).Return(false, nil).Once()
	mockNetworkRepo.EXPECT().FindByOrganizationID(ctx, 1).Return(siblings, nil).Once()
	mockNetworkRepo.EXPECT().Create(ctx, mock.MatchedBy(func(n *entity.Network) bool {
		return n.OrganizationID == 1 && n.Network == "10.1.0.0" && n.CIDR == 16
	})).Run(func(_ context.Context, n *entity.Network) {
		n.ID = 6
	}).Return(nil).Once()

	useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.Equal(t, 6, output.Network.ID)

	requireSingleAuditEvent(t, rec, entity.AuditCreate, 6)

	mockOrgRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestCreateNetworkUseCase_OverlapIsScopedToTheOrganization(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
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
	mockNetworkRepo.EXPECT().Create(ctx, mock.MatchedBy(func(n *entity.Network) bool {
		return n.OrganizationID == 2 && n.Network == "10.0.0.0" && n.CIDR == 8
	})).Return(nil).Once()

	useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.Equal(t, 2, output.Network.OrganizationID)

	event := requireSingleAuditEvent(t, rec, entity.AuditCreate, output.Network.ID)
	require.Equal(t, 2, decodeNetworkSnapshot(t, event.After).OrganizationID)

	mockOrgRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestCreateNetworkUseCase_SiblingLookupError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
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

	useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}

func TestCreateNetworkUseCase_AuditInsertError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	auditErr := errors.NewInternalError("failed to insert audit event", nil)
	rec.Repo.FailInsert(auditErr)

	input := CreateNetworkInput{
		OrganizationID: 1,
		Network:        "172.10.0.0",
		CIDR:           16,
		Description:    "Test network",
	}

	mockOrgRepo.EXPECT().Exists(ctx, 1).Return(true, nil).Once()
	mockNetworkRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "172.10.0.0", 16).Return(false, nil).Once()
	mockNetworkRepo.EXPECT().FindByOrganizationID(ctx, 1).Return([]*entity.Network{}, nil).Once()
	mockNetworkRepo.EXPECT().Create(ctx, mock.MatchedBy(func(n *entity.Network) bool {
		return n.OrganizationID == 1 && n.Network == "172.10.0.0" && n.CIDR == 16
	})).Return(nil).Once()

	useCase := NewCreateNetworkUseCase(mockNetworkRepo, mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.ErrorIs(t, err, auditErr)

	require.Equal(t, 1, rec.Tx.Calls())
	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
	mockNetworkRepo.AssertExpectations(t)
}
