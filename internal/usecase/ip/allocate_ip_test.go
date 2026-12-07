package ip

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/usecase/audit/audittest"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestAllocateIPUseCase_Success(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	input := AllocateIPInput{
		SubnetID:   1,
		IPAddress:  "192.168.1.10",
		MACAddress: "11:22:33:44:55:66",
		Status:     entity.StatusAssigned,
		Hostname:   "srv-test-01",
		Note:       "Server 01",
	}

	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()
	mockIPRepo.EXPECT().ExistsInSubnet(ctx, 1, "192.168.1.10").Return(false, nil).Once()
	mockIPRepo.EXPECT().Create(ctx, mock.MatchedBy(func(ip *entity.IP) bool {
		return ip.SubnetID == 1 &&
			ip.IPAddress == "192.168.1.10" &&
			ip.Hostname == "srv-test-01" &&
			ip.Status == entity.StatusAssigned
	})).Run(func(_ context.Context, ip *entity.IP) {
		ip.ID = 2
	}).Return(nil).Once()

	useCase := NewAllocateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.IP)

	require.Equal(t, 2, output.IP.ID)
	require.Equal(t, 1, output.IP.SubnetID)
	require.Equal(t, "192.168.1.10", output.IP.IPAddress)
	require.Equal(t, "11:22:33:44:55:66", output.IP.MACAddress)
	require.Equal(t, entity.StatusAssigned, output.IP.Status)
	require.Equal(t, "srv-test-01", output.IP.Hostname)
	require.Equal(t, "Server 01", output.IP.Note)

	require.Equal(t, 1, rec.Tx.Calls())

	event := requireSingleAuditEvent(t, rec, entity.AuditCreate, entity.AuditIP, 2)
	require.Nil(t, event.Before)

	after := decodeIPSnapshot(t, event.After)
	require.Equal(t, 2, after.ID)
	require.Equal(t, 1, after.SubnetID)
	require.Equal(t, "192.168.1.10", after.IPAddress)
	require.Equal(t, "srv-test-01", after.Hostname)
	require.Equal(t, entity.StatusAssigned, after.Status)

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
}

func TestAllocateIPUseCase_ReservedStatus(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	input := AllocateIPInput{
		SubnetID:  1,
		IPAddress: "192.168.1.1",
		Status:    entity.StatusReserved,
		Hostname:  "gateway",
	}

	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()
	mockIPRepo.EXPECT().ExistsInSubnet(ctx, 1, "192.168.1.1").Return(false, nil).Once()
	mockIPRepo.EXPECT().Create(ctx, mock.MatchedBy(func(ip *entity.IP) bool {
		return ip.IPAddress == "192.168.1.1" && ip.Status == entity.StatusReserved
	})).Run(func(_ context.Context, ip *entity.IP) {
		ip.ID = 3
	}).Return(nil).Once()

	useCase := NewAllocateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.IP)

	require.True(t, output.IP.IsReserved())
	require.False(t, output.IP.IsAssigned())
	require.Empty(t, output.IP.MACAddress)
	require.Empty(t, output.IP.Note)

	event := requireSingleAuditEvent(t, rec, entity.AuditCreate, entity.AuditIP, 3)
	require.Equal(t, entity.StatusReserved, decodeIPSnapshot(t, event.After).Status)

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
}

func TestAllocateIPUseCase_NormalizedData(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	input := AllocateIPInput{
		SubnetID:   1,
		IPAddress:  "   192.168.1.20   ",
		MACAddress: "   11:22:33:44:55:66   ",
		Status:     entity.StatusAssigned,
		Hostname:   "   srv-test-02   ",
		Note:       "   Server 02   ",
	}

	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()
	mockIPRepo.EXPECT().ExistsInSubnet(ctx, 1, "192.168.1.20").Return(false, nil).Once()
	mockIPRepo.EXPECT().Create(ctx, mock.MatchedBy(func(ip *entity.IP) bool {
		return ip.SubnetID == 1 &&
			ip.IPAddress == "192.168.1.20" &&
			ip.Hostname == "srv-test-02" &&
			ip.Status == entity.StatusAssigned
	})).Run(func(_ context.Context, ip *entity.IP) {
		ip.ID = 2
	}).Return(nil).Once()

	useCase := NewAllocateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.IP)

	require.Equal(t, 2, output.IP.ID)
	require.Equal(t, 1, output.IP.SubnetID)
	require.Equal(t, "192.168.1.20", output.IP.IPAddress)
	require.Equal(t, "11:22:33:44:55:66", output.IP.MACAddress)
	require.Equal(t, entity.StatusAssigned, output.IP.Status)
	require.Equal(t, "srv-test-02", output.IP.Hostname)
	require.Equal(t, "Server 02", output.IP.Note)

	event := requireSingleAuditEvent(t, rec, entity.AuditCreate, entity.AuditIP, 2)
	after := decodeIPSnapshot(t, event.After)
	require.Equal(t, "192.168.1.20", after.IPAddress)
	require.Equal(t, "srv-test-02", after.Hostname)

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
}

func TestAllocateIPUseCase_SubnetNotFound(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	input := AllocateIPInput{
		SubnetID:   999,
		IPAddress:  "192.168.1.30",
		MACAddress: "11:22:33:44:55:66",
		Status:     entity.StatusAssigned,
		Hostname:   "srv-test-03",
	}

	notFoundErr := errors.NewNotFoundError(999, "subnet")
	mockSubnetRepo.EXPECT().FindByID(ctx, 999).Return(nil, notFoundErr).Once()

	useCase := NewAllocateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	notFound := &errors.NotFoundError{}
	require.ErrorAs(t, err, &notFound)
	require.Equal(t, 999, notFound.ID)
	require.Equal(t, "subnet", notFound.Resource)

	requireNoAuditEvent(t, rec)

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
}

func TestAllocateIPUseCase_IPOutsideSubnet(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	input := AllocateIPInput{
		SubnetID:  1,
		IPAddress: "192.168.2.10",
		Status:    entity.StatusAssigned,
		Hostname:  "srv-test-00",
	}

	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()

	useCase := NewAllocateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	coreRuleErr := &errors.CoreRuleError{}
	require.ErrorAs(t, err, &coreRuleErr)
	require.Equal(t, "ip_containment", coreRuleErr.Rule)

	requireNoAuditEvent(t, rec)

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
}

func TestAllocateIPUseCase_ReservedAddresses(t *testing.T) {
	tests := []struct {
		name      string
		ipAddress string
	}{
		{name: "network address is rejected", ipAddress: "192.168.1.0"},
		{name: "broadcast address is rejected", ipAddress: "192.168.1.255"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockIPRepo := mocks.NewIPRepositoryMock(t)
			mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
			calculator := service.NewIPCalculator()
			rec := audittest.New()
			ctx := context.Background()

			input := AllocateIPInput{
				SubnetID:  1,
				IPAddress: tt.ipAddress,
				Status:    entity.StatusAssigned,
				Hostname:  "server",
			}

			mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()

			useCase := NewAllocateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

			output, err := useCase.Execute(ctx, input)

			require.Error(t, err)
			require.Nil(t, output)

			coreRuleErr := &errors.CoreRuleError{}
			require.ErrorAs(t, err, &coreRuleErr)
			require.Equal(t, "reserved_address", coreRuleErr.Rule)

			requireNoAuditEvent(t, rec)

			mockSubnetRepo.AssertExpectations(t)
			mockIPRepo.AssertExpectations(t)
		})
	}
}

func TestAllocateIPUseCase_IPAlreadyAllocated(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	input := AllocateIPInput{
		SubnetID:  1,
		IPAddress: "192.168.1.10",
		Status:    entity.StatusAssigned,
		Hostname:  "server",
	}

	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()
	mockIPRepo.EXPECT().ExistsInSubnet(ctx, 1, "192.168.1.10").Return(true, nil).Once()

	useCase := NewAllocateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	conflictErr := &errors.ConflictError{}
	require.ErrorAs(t, err, &conflictErr)
	require.Equal(t, "ip", conflictErr.Resource)

	requireNoAuditEvent(t, rec)

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
}

func TestAllocateIPUseCase_InvalidInput(t *testing.T) {
	tests := []struct {
		name        string
		input       AllocateIPInput
		expectedErr string
	}{
		{
			name: "invalid ipv4 address",
			input: AllocateIPInput{
				SubnetID:  1,
				IPAddress: "192.168.1.299",
				Status:    entity.StatusAssigned,
				Hostname:  "server",
			},
			expectedErr: "invalid ipv4",
		},
		{
			name: "empty hostname",
			input: AllocateIPInput{
				SubnetID:  1,
				IPAddress: "192.168.1.10",
				Status:    entity.StatusAssigned,
				Hostname:  "",
			},
			expectedErr: "hostname required",
		},
		{
			name: "hostname too long",
			input: AllocateIPInput{
				SubnetID:  1,
				IPAddress: "192.168.1.10",
				Status:    entity.StatusAssigned,
				Hostname:  "hostname-is-tooooooooooooooooooooo-long",
			},
			expectedErr: "hostname must not exceed 32 characters",
		},
		{
			name: "mac address too long",
			input: AllocateIPInput{
				SubnetID:   1,
				IPAddress:  "192.168.1.10",
				Status:     entity.StatusAssigned,
				Hostname:   "server",
				MACAddress: "11:22:33:44:55:66:77",
			},
			expectedErr: "mac address must not exceed 17 characters",
		},
		{
			name: "note too long",
			input: AllocateIPInput{
				SubnetID:  1,
				IPAddress: "192.168.1.10",
				Status:    entity.StatusAssigned,
				Hostname:  "server",
				Note:      strings.Repeat("n", 129),
			},
			expectedErr: "note must not exceed 128 characters",
		},
		{
			name: "unknown status",
			input: AllocateIPInput{
				SubnetID:  1,
				IPAddress: "192.168.1.10",
				Status:    "unknown",
				Hostname:  "server",
			},
			expectedErr: "status must be 'assigned' or 'reserved'",
		},
		{
			name: "empty status",
			input: AllocateIPInput{
				SubnetID:  1,
				IPAddress: "192.168.1.10",
				Status:    "",
				Hostname:  "server",
			},
			expectedErr: "status must be 'assigned' or 'reserved'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockIPRepo := mocks.NewIPRepositoryMock(t)
			mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
			calculator := service.NewIPCalculator()
			rec := audittest.New()
			ctx := context.Background()

			mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()

			useCase := NewAllocateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

			output, err := useCase.Execute(ctx, tt.input)

			require.Error(t, err)
			require.Nil(t, output)
			require.Contains(t, err.Error(), tt.expectedErr)

			validationErr := &errors.ValidationError{}
			require.ErrorAs(t, err, &validationErr)

			requireNoAuditEvent(t, rec)

			mockSubnetRepo.AssertExpectations(t)
			mockIPRepo.AssertExpectations(t)
		})
	}
}

func TestAllocateIPUseCase_ExistsInSubnetError(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	input := AllocateIPInput{
		SubnetID:  1,
		IPAddress: "192.168.1.10",
		Status:    entity.StatusAssigned,
		Hostname:  "server01",
	}

	dbError := errors.NewInternalError("failed to check IP existence in subnet", nil)
	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()
	mockIPRepo.EXPECT().ExistsInSubnet(ctx, 1, "192.168.1.10").Return(false, dbError).Once()

	useCase := NewAllocateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
}

func TestAllocateIPUseCase_CreateError(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	input := AllocateIPInput{
		SubnetID:  1,
		IPAddress: "192.168.1.10",
		Status:    entity.StatusAssigned,
		Hostname:  "server01",
	}

	dbError := errors.NewInternalError("failed to create IP allocation", nil)
	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()
	mockIPRepo.EXPECT().ExistsInSubnet(ctx, 1, "192.168.1.10").Return(false, nil).Once()
	mockIPRepo.EXPECT().Create(ctx, mock.AnythingOfType("*entity.IP")).Return(dbError).Once()

	useCase := NewAllocateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
}

func TestAllocateIPUseCase_AuditInsertError(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	auditErr := errors.NewInternalError("failed to insert audit event", nil)
	rec.Repo.FailInsert(auditErr)

	input := AllocateIPInput{
		SubnetID:  1,
		IPAddress: "192.168.1.10",
		Status:    entity.StatusAssigned,
		Hostname:  "server01",
	}

	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()
	mockIPRepo.EXPECT().ExistsInSubnet(ctx, 1, "192.168.1.10").Return(false, nil).Once()
	mockIPRepo.EXPECT().Create(ctx, mock.MatchedBy(func(ip *entity.IP) bool {
		return ip.IPAddress == "192.168.1.10"
	})).Return(nil).Once()

	useCase := NewAllocateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, auditErr, err)

	require.Equal(t, 1, rec.Tx.Calls())
	requireNoAuditEvent(t, rec)

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
}

func TestAllocateIPUseCase_EdgeIPAddressesWithinSubnet(t *testing.T) {
	tests := []struct {
		name      string
		ipAddress string
	}{
		{
			name:      "first usable address",
			ipAddress: "192.168.1.1",
		},
		{
			name:      "last usable address",
			ipAddress: "192.168.1.254",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockIPRepo := mocks.NewIPRepositoryMock(t)
			mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
			calculator := service.NewIPCalculator()
			rec := audittest.New()
			ctx := context.Background()

			input := AllocateIPInput{
				SubnetID:  1,
				IPAddress: tt.ipAddress,
				Status:    entity.StatusAssigned,
				Hostname:  "server01",
			}

			mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()
			mockIPRepo.EXPECT().ExistsInSubnet(ctx, 1, tt.ipAddress).Return(false, nil).Once()
			mockIPRepo.EXPECT().Create(ctx, mock.MatchedBy(func(ip *entity.IP) bool {
				return ip.IPAddress == tt.ipAddress
			})).Run(func(_ context.Context, ip *entity.IP) {
				ip.ID = 4
			}).Return(nil).Once()

			useCase := NewAllocateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

			output, err := useCase.Execute(ctx, input)

			require.NoError(t, err)
			require.Equal(t, tt.ipAddress, output.IP.IPAddress)

			requireSingleAuditEvent(t, rec, entity.AuditCreate, entity.AuditIP, 4)

			mockSubnetRepo.AssertExpectations(t)
			mockIPRepo.AssertExpectations(t)
		})
	}
}
