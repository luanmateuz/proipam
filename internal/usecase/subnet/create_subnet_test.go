package subnet

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/usecase/audit/audittest"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func newTestNetworkBlock(network string, cidr int) *entity.Network {
	return &entity.Network{
		ID:             1,
		OrganizationID: 1,
		Network:        network,
		CIDR:           cidr,
		Description:    "Test network",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
}

func TestCreateSubnetUseCase_Success(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	vlan100 := 100

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "10.0.1.0",
		CIDR:        24,
		Name:        "Production Subnet",
		Description: "Production environment",
		VlanID:      &vlan100,
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newTestNetworkBlock("10.0.0.0", 16), nil).Once()
	mockSubnetRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "10.0.1.0", 24).Return(false, nil).Once()
	mockSubnetRepo.EXPECT().FindByNetworkBlockID(ctx, 1).Return([]*entity.Subnet{}, nil).Once()
	mockSubnetRepo.EXPECT().Create(ctx, mock.MatchedBy(func(s *entity.Subnet) bool {
		return s.NetworkID == 1 &&
			s.Network == "10.0.1.0" &&
			s.CIDR == 24 &&
			s.Name == "Production Subnet"
	})).Run(func(_ context.Context, s *entity.Subnet) {
		s.ID = 5
	}).Return(nil).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Subnet)

	require.Equal(t, 5, output.Subnet.ID)
	require.Equal(t, 1, output.Subnet.NetworkID)
	require.Equal(t, "Production Subnet", output.Subnet.Name)
	require.Equal(t, "10.0.1.0", output.Subnet.Network)
	require.Equal(t, 24, output.Subnet.CIDR)
	require.Equal(t, &vlan100, output.Subnet.VlanID)
	require.Equal(t, "Production environment", output.Subnet.Description)

	require.Equal(t, 1, rec.Tx.Calls())

	event := requireSingleAuditEvent(t, rec, entity.AuditCreate, entity.AuditSubnet, 5)
	require.Nil(t, event.Before)

	after := decodeSubnetSnapshot(t, event.After)
	require.Equal(t, 5, after.ID)
	require.Equal(t, "Production Subnet", after.Name)
	require.Equal(t, "10.0.1.0", after.Network)
	require.Equal(t, 24, after.CIDR)
	require.NotNil(t, after.VlanID)
	require.Equal(t, 100, *after.VlanID)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_Success_WithoutVLAN(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "192.168.1.0",
		CIDR:        24,
		Name:        "Dev Subnet",
		Description: "Development",
		VlanID:      nil,
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newTestNetworkBlock("192.168.0.0", 16), nil).Once()
	mockSubnetRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "192.168.1.0", 24).Return(false, nil).Once()
	mockSubnetRepo.EXPECT().FindByNetworkBlockID(ctx, 1).Return([]*entity.Subnet{}, nil).Once()
	mockSubnetRepo.EXPECT().Create(ctx, mock.MatchedBy(func(s *entity.Subnet) bool {
		return s.Name == "Dev Subnet" && s.VlanID == nil
	})).Run(func(_ context.Context, s *entity.Subnet) {
		s.ID = 6
	}).Return(nil).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Subnet)

	require.Equal(t, 1, output.Subnet.NetworkID)
	require.Equal(t, "Dev Subnet", output.Subnet.Name)
	require.Nil(t, output.Subnet.VlanID)

	event := requireSingleAuditEvent(t, rec, entity.AuditCreate, entity.AuditSubnet, 6)
	after := decodeSubnetSnapshot(t, event.After)
	require.Nil(t, after.VlanID)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_NetworkNotFound(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateSubnetInput{
		NetworkID:   999,
		Network:     "10.0.1.0",
		CIDR:        24,
		Name:        "Test Subnet",
		Description: "Test",
		VlanID:      nil,
	}

	notFoundErr := errors.NewNotFoundError(999, "network")
	mockNetworkRepo.EXPECT().FindByID(ctx, 999).Return(nil, notFoundErr).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	notFound := &errors.NotFoundError{}
	require.ErrorAs(t, err, &notFound)
	require.Equal(t, 999, notFound.ID)
	require.Equal(t, "network", notFound.Resource)

	requireNoAuditEvent(t, rec)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_SubnetAlreadyExists(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "10.0.1.0",
		CIDR:        24,
		Name:        "Duplicate Subnet",
		Description: "Test",
		VlanID:      nil,
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newTestNetworkBlock("10.0.0.0", 16), nil).Once()
	mockSubnetRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "10.0.1.0", 24).Return(true, nil).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	conflictErr := &errors.ConflictError{}
	require.ErrorAs(t, err, &conflictErr)
	require.Equal(t, "subnet", conflictErr.Resource)
	require.Contains(t, err.Error(), "already exists")

	requireNoAuditEvent(t, rec)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_SubnetOutsideNetworkBlock(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "192.168.1.0", // Outside 10.0.0.0/16
		CIDR:        24,
		Name:        "Invalid Subnet",
		Description: "Outside network block",
		VlanID:      nil,
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newTestNetworkBlock("10.0.0.0", 16), nil).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	coreRuleErr := &errors.CoreRuleError{}
	require.ErrorAs(t, err, &coreRuleErr)
	require.Equal(t, "subnet_containment", coreRuleErr.Rule)

	requireNoAuditEvent(t, rec)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_InvalidSubnetCIDR(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "10.0.0.0",
		CIDR:        16, // Larger than the network block's /24
		Name:        "Invalid Subnet",
		Description: "Invalid CIDR",
		VlanID:      nil,
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newTestNetworkBlock("10.0.0.0", 24), nil).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	validationErr := &errors.ValidationError{}
	require.ErrorAs(t, err, &validationErr)
	require.Equal(t, "network", validationErr.Field)
	require.Contains(t, err.Error(), "must not be shorter than network block CIDR")

	requireNoAuditEvent(t, rec)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_NetworkNotOnCIDRBoundary(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "10.0.1.5",
		CIDR:        24,
		Name:        "Misaligned Subnet",
		Description: "Test",
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newTestNetworkBlock("10.0.0.0", 16), nil).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	validationErr := &errors.ValidationError{}
	require.ErrorAs(t, err, &validationErr)
	require.Equal(t, "network", validationErr.Field)
	require.Contains(t, err.Error(), "10.0.1.0")

	requireNoAuditEvent(t, rec)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_RepositoryCreateError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "10.0.1.0",
		CIDR:        24,
		Name:        "Test Subnet",
		Description: "Test",
		VlanID:      nil,
	}

	dbError := errors.NewInternalError("failed to create subnet", nil)

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newTestNetworkBlock("10.0.0.0", 16), nil).Once()
	mockSubnetRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "10.0.1.0", 24).Return(false, nil).Once()
	mockSubnetRepo.EXPECT().FindByNetworkBlockID(ctx, 1).Return([]*entity.Subnet{}, nil).Once()
	mockSubnetRepo.EXPECT().Create(ctx, mock.AnythingOfType("*entity.Subnet")).Return(dbError).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_AuditInsertError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	auditErr := errors.NewInternalError("failed to insert audit event", nil)
	rec.Repo.FailInsert(auditErr)

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "10.0.1.0",
		CIDR:        24,
		Name:        "Test Subnet",
		Description: "Test",
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newTestNetworkBlock("10.0.0.0", 16), nil).Once()
	mockSubnetRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "10.0.1.0", 24).Return(false, nil).Once()
	mockSubnetRepo.EXPECT().FindByNetworkBlockID(ctx, 1).Return([]*entity.Subnet{}, nil).Once()
	mockSubnetRepo.EXPECT().Create(ctx, mock.AnythingOfType("*entity.Subnet")).Return(nil).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, auditErr, err)

	require.Equal(t, 1, rec.Tx.Calls())
	requireNoAuditEvent(t, rec)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_ExistsByNetworkCIDRError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "10.0.1.0",
		CIDR:        24,
		Name:        "Test Subnet",
		Description: "Test",
		VlanID:      nil,
	}

	dbError := errors.NewInternalError("database error", nil)

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newTestNetworkBlock("10.0.0.0", 16), nil).Once()
	mockSubnetRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "10.0.1.0", 24).Return(false, dbError).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_InvalidSubnetName(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "10.0.1.0",
		CIDR:        24,
		Name:        "", // Empty name
		Description: "Test",
		VlanID:      nil,
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newTestNetworkBlock("10.0.0.0", 16), nil).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	validationErr := &errors.ValidationError{}
	require.ErrorAs(t, err, &validationErr)
	require.Equal(t, "name", validationErr.Field)

	requireNoAuditEvent(t, rec)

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
		{"smallest subnet inside an existing subnet", "10.0.1.48", 30},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
			mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
			rec := audittest.New()
			ctx := context.Background()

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

			mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newTestNetworkBlock("10.0.0.0", 16), nil).Once()
			mockSubnetRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, tc.network, tc.cidr).Return(false, nil).Once()
			mockSubnetRepo.EXPECT().FindByNetworkBlockID(ctx, 1).Return(existing, nil).Once()

			useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo, rec.Recorder)

			output, err := useCase.Execute(ctx, input)

			require.Error(t, err)
			require.Nil(t, output)

			coreRuleErr := &errors.CoreRuleError{}
			require.ErrorAs(t, err, &coreRuleErr)
			require.Equal(t, "subnet_overlap", coreRuleErr.Rule)
			require.Contains(t, err.Error(), "10.0.1.0/24")

			requireNoAuditEvent(t, rec)

			mockNetworkRepo.AssertExpectations(t)
			mockSubnetRepo.AssertExpectations(t)
		})
	}
}

func TestCreateSubnetUseCase_AdjacentSubnetIsAllowed(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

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

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newTestNetworkBlock("10.0.0.0", 16), nil).Once()
	mockSubnetRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "10.0.1.128", 25).Return(false, nil).Once()
	mockSubnetRepo.EXPECT().FindByNetworkBlockID(ctx, 1).Return(existing, nil).Once()
	mockSubnetRepo.EXPECT().Create(ctx, mock.MatchedBy(func(s *entity.Subnet) bool {
		return s.Network == "10.0.1.128" && s.CIDR == 25
	})).Run(func(_ context.Context, s *entity.Subnet) {
		s.ID = 10
	}).Return(nil).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.Equal(t, "10.0.1.128", output.Subnet.Network)

	requireSingleAuditEvent(t, rec, entity.AuditCreate, entity.AuditSubnet, 10)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestCreateSubnetUseCase_SiblingLookupError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateSubnetInput{
		NetworkID:   1,
		Network:     "10.0.1.0",
		CIDR:        24,
		Name:        "Test Subnet",
		Description: "Test",
	}

	dbError := errors.NewInternalError("failed to find subnets by network block", nil)

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newTestNetworkBlock("10.0.0.0", 16), nil).Once()
	mockSubnetRepo.EXPECT().ExistsByNetworkCIDR(ctx, 1, "10.0.1.0", 24).Return(false, nil).Once()
	mockSubnetRepo.EXPECT().FindByNetworkBlockID(ctx, 1).Return(nil, dbError).Once()

	useCase := NewCreateSubnetUseCase(mockNetworkRepo, mockSubnetRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockNetworkRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}
