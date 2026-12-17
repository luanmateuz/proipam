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

func TestUpdateIPUseCase_HostnameOnly(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	existing := newTestIP(10, 1, "192.168.1.50", "old-host")
	createdAt := existing.CreatedAt

	input := UpdateIPInput{
		ID:         10,
		IPAddress:  "192.168.1.50",
		MACAddress: "AA:BB:CC:DD:EE:FF",
		Status:     entity.StatusAssigned,
		Hostname:   "new-host",
		Note:       "Updated note",
	}

	mockIPRepo.EXPECT().FindByID(ctx, 10).Return(existing, nil).Once()
	mockIPRepo.EXPECT().Update(ctx, mock.MatchedBy(func(ip *entity.IP) bool {
		return ip.ID == 10 &&
			ip.IPAddress == "192.168.1.50" &&
			ip.Hostname == "new-host" &&
			ip.MACAddress == "AA:BB:CC:DD:EE:FF" &&
			ip.Note == "Updated note"
	})).Return(nil).Once()

	useCase := NewUpdateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.IP)

	require.Equal(t, "new-host", output.IP.Hostname)
	require.Equal(t, "192.168.1.50", output.IP.IPAddress)
	require.Equal(t, createdAt, output.IP.CreatedAt)

	require.Equal(t, 1, rec.Tx.Calls())

	event := requireSingleAuditEvent(t, rec, entity.AuditUpdate, entity.AuditIP, 10)

	before := decodeIPSnapshot(t, event.Before)
	require.Equal(t, "old-host", before.Hostname)
	require.Equal(t, "aa:bb:cc:dd:ee:ff", before.MACAddress)

	after := decodeIPSnapshot(t, event.After)
	require.Equal(t, "new-host", after.Hostname)
	require.Equal(t, "AA:BB:CC:DD:EE:FF", after.MACAddress)
	require.Equal(t, "Updated note", after.Note)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateIPUseCase_AddressChangedWithinSubnet(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	existing := newTestIP(10, 1, "192.168.1.50", "server01")

	input := UpdateIPInput{
		ID:        10,
		IPAddress: "192.168.1.60",
		Status:    entity.StatusAssigned,
		Hostname:  "server01",
	}

	mockIPRepo.EXPECT().FindByID(ctx, 10).Return(existing, nil).Once()
	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()
	mockIPRepo.EXPECT().ExistsInSubnet(ctx, 1, "192.168.1.60").Return(false, nil).Once()
	mockIPRepo.EXPECT().Update(ctx, mock.MatchedBy(func(ip *entity.IP) bool {
		return ip.ID == 10 && ip.SubnetID == 1 && ip.IPAddress == "192.168.1.60"
	})).Return(nil).Once()

	useCase := NewUpdateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.Equal(t, "192.168.1.60", output.IP.IPAddress)

	event := requireSingleAuditEvent(t, rec, entity.AuditUpdate, entity.AuditIP, 10)
	require.Equal(t, "192.168.1.50", decodeIPSnapshot(t, event.Before).IPAddress)
	require.Equal(t, "192.168.1.60", decodeIPSnapshot(t, event.After).IPAddress)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateIPUseCase_RejectsAddressOutsideSubnet(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	existing := newTestIP(10, 1, "192.168.1.50", "server01")

	input := UpdateIPInput{
		ID:        10,
		IPAddress: "8.8.8.8", // valid IPv4, but far outside 192.168.1.0/24
		Status:    entity.StatusAssigned,
		Hostname:  "server01",
	}

	mockIPRepo.EXPECT().FindByID(ctx, 10).Return(existing, nil).Once()
	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()

	useCase := NewUpdateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	coreRuleErr := &errors.CoreRuleError{}
	require.ErrorAs(t, err, &coreRuleErr)
	require.Equal(t, "ip_containment", coreRuleErr.Rule)

	requireNoAuditEvent(t, rec)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateIPUseCase_RejectsReservedAddresses(t *testing.T) {
	tests := []struct {
		name      string
		ipAddress string
	}{
		{
			name:      "cannot move onto the network address",
			ipAddress: "192.168.1.0",
		},
		{
			name:      "cannot move onto the broadcast address",
			ipAddress: "192.168.1.255",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockIPRepo := mocks.NewIPRepositoryMock(t)
			mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
			calculator := service.NewIPCalculator()
			rec := audittest.New()
			ctx := context.Background()

			existing := newTestIP(10, 1, "192.168.1.50", "server01")

			input := UpdateIPInput{
				ID:        10,
				IPAddress: tt.ipAddress,
				Status:    entity.StatusAssigned,
				Hostname:  "server01",
			}

			mockIPRepo.EXPECT().FindByID(ctx, 10).Return(existing, nil).Once()
			mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()

			useCase := NewUpdateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

			output, err := useCase.Execute(ctx, input)

			require.Error(t, err)
			require.Nil(t, output)

			coreRuleErr := &errors.CoreRuleError{}
			require.ErrorAs(t, err, &coreRuleErr)
			require.Equal(t, "reserved_address", coreRuleErr.Rule)

			requireNoAuditEvent(t, rec)

			mockIPRepo.AssertExpectations(t)
			mockSubnetRepo.AssertExpectations(t)
		})
	}
}

func TestUpdateIPUseCase_NormalizesAddressBeforeDuplicateCheck(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	existing := newTestIP(10, 1, "192.168.1.50", "server01")

	input := UpdateIPInput{
		ID:        10,
		IPAddress: "  192.168.1.70 ",
		Status:    entity.StatusAssigned,
		Hostname:  "server01",
	}

	mockIPRepo.EXPECT().FindByID(ctx, 10).Return(existing, nil).Once()
	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()
	mockIPRepo.EXPECT().ExistsInSubnet(ctx, 1, "192.168.1.70").Return(false, nil).Once()
	mockIPRepo.EXPECT().Update(ctx, mock.MatchedBy(func(ip *entity.IP) bool {
		return ip.IPAddress == "192.168.1.70"
	})).Return(nil).Once()

	useCase := NewUpdateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.Equal(t, "192.168.1.70", output.IP.IPAddress)

	event := requireSingleAuditEvent(t, rec, entity.AuditUpdate, entity.AuditIP, 10)
	require.Equal(t, "192.168.1.70", decodeIPSnapshot(t, event.After).IPAddress)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateIPUseCase_NewAddressAlreadyAllocated(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	existing := newTestIP(10, 1, "192.168.1.50", "server01")

	input := UpdateIPInput{
		ID:        10,
		IPAddress: "192.168.1.60",
		Status:    entity.StatusAssigned,
		Hostname:  "server01",
	}

	mockIPRepo.EXPECT().FindByID(ctx, 10).Return(existing, nil).Once()
	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()
	mockIPRepo.EXPECT().ExistsInSubnet(ctx, 1, "192.168.1.60").Return(true, nil).Once()

	useCase := NewUpdateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	conflictErr := &errors.ConflictError{}
	require.ErrorAs(t, err, &conflictErr)
	require.Equal(t, "ip", conflictErr.Resource)

	requireNoAuditEvent(t, rec)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateIPUseCase_IPNotFound(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	input := UpdateIPInput{
		ID:        999,
		IPAddress: "192.168.1.60",
		Status:    entity.StatusAssigned,
		Hostname:  "server01",
	}

	notFoundErr := errors.NewNotFoundError(999, "ip")
	mockIPRepo.EXPECT().FindByID(ctx, 999).Return(nil, notFoundErr).Once()

	useCase := NewUpdateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	notFound := &errors.NotFoundError{}
	require.ErrorAs(t, err, &notFound)
	require.Equal(t, 999, notFound.ID)

	requireNoAuditEvent(t, rec)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateIPUseCase_SubnetNotFoundOnAddressChange(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	existing := newTestIP(10, 7, "192.168.1.50", "server01")

	input := UpdateIPInput{
		ID:        10,
		IPAddress: "192.168.1.60",
		Status:    entity.StatusAssigned,
		Hostname:  "server01",
	}

	notFoundErr := errors.NewNotFoundError(7, "subnet")
	mockIPRepo.EXPECT().FindByID(ctx, 10).Return(existing, nil).Once()
	mockSubnetRepo.EXPECT().FindByID(ctx, 7).Return(nil, notFoundErr).Once()

	useCase := NewUpdateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, notFoundErr, err)

	requireNoAuditEvent(t, rec)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateIPUseCase_InvalidInput(t *testing.T) {
	tests := []struct {
		name        string
		input       UpdateIPInput
		expectedErr string
	}{
		{
			name: "invalid ipv4 address",
			input: UpdateIPInput{
				ID:        10,
				IPAddress: "not-an-ip",
				Status:    entity.StatusAssigned,
				Hostname:  "server01",
			},
			expectedErr: "invalid ipv4",
		},
		{
			name: "empty hostname",
			input: UpdateIPInput{
				ID:        10,
				IPAddress: "192.168.1.60",
				Status:    entity.StatusAssigned,
				Hostname:  "",
			},
			expectedErr: "hostname required",
		},
		{
			name: "hostname too long",
			input: UpdateIPInput{
				ID:        10,
				IPAddress: "192.168.1.60",
				Status:    entity.StatusAssigned,
				Hostname:  strings.Repeat("h", 33),
			},
			expectedErr: "hostname must not exceed 32 characters",
		},
		{
			name: "note too long",
			input: UpdateIPInput{
				ID:        10,
				IPAddress: "192.168.1.60",
				Status:    entity.StatusAssigned,
				Hostname:  "server01",
				Note:      strings.Repeat("n", 129),
			},
			expectedErr: "note must not exceed 128 characters",
		},
		{
			name: "unknown status",
			input: UpdateIPInput{
				ID:        10,
				IPAddress: "192.168.1.60",
				Status:    "available",
				Hostname:  "server01",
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

			existing := newTestIP(10, 1, "192.168.1.50", "server01")
			mockIPRepo.EXPECT().FindByID(ctx, 10).Return(existing, nil).Once()

			useCase := NewUpdateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

			output, err := useCase.Execute(ctx, tt.input)

			require.Error(t, err)
			require.Nil(t, output)
			require.Contains(t, err.Error(), tt.expectedErr)

			validationErr := &errors.ValidationError{}
			require.ErrorAs(t, err, &validationErr)

			requireNoAuditEvent(t, rec)

			mockIPRepo.AssertExpectations(t)
			mockSubnetRepo.AssertExpectations(t)
		})
	}
}

func TestUpdateIPUseCase_ExistsInSubnetError(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	existing := newTestIP(10, 1, "192.168.1.50", "server01")

	input := UpdateIPInput{
		ID:        10,
		IPAddress: "192.168.1.60",
		Status:    entity.StatusAssigned,
		Hostname:  "server01",
	}

	dbError := errors.NewInternalError("failed to check IP existence in subnet", nil)
	mockIPRepo.EXPECT().FindByID(ctx, 10).Return(existing, nil).Once()
	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()
	mockIPRepo.EXPECT().ExistsInSubnet(ctx, 1, "192.168.1.60").Return(false, dbError).Once()

	useCase := NewUpdateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateIPUseCase_UpdateRepositoryError(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	existing := newTestIP(10, 1, "192.168.1.50", "server01")

	input := UpdateIPInput{
		ID:        10,
		IPAddress: "192.168.1.50",
		Status:    entity.StatusAssigned,
		Hostname:  "renamed",
	}

	dbError := errors.NewInternalError("failed to update IP allocation", nil)
	mockIPRepo.EXPECT().FindByID(ctx, 10).Return(existing, nil).Once()
	mockIPRepo.EXPECT().Update(ctx, mock.MatchedBy(func(ip *entity.IP) bool {
		return ip.ID == 10 && ip.Hostname == "renamed"
	})).Return(dbError).Once()

	useCase := NewUpdateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateIPUseCase_AuditInsertError(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	auditErr := errors.NewInternalError("failed to insert audit event", nil)
	rec.Repo.FailInsert(auditErr)

	existing := newTestIP(10, 1, "192.168.1.50", "server01")

	input := UpdateIPInput{
		ID:        10,
		IPAddress: "192.168.1.50",
		Status:    entity.StatusAssigned,
		Hostname:  "renamed",
	}

	mockIPRepo.EXPECT().FindByID(ctx, 10).Return(existing, nil).Once()
	mockIPRepo.EXPECT().Update(ctx, mock.MatchedBy(func(ip *entity.IP) bool {
		return ip.ID == 10 && ip.Hostname == "renamed"
	})).Return(nil).Once()

	useCase := NewUpdateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, auditErr, err)

	require.Equal(t, 1, rec.Tx.Calls())
	requireNoAuditEvent(t, rec)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateIPUseCase_UpdateConflictFromRepository(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	calculator := service.NewIPCalculator()
	rec := audittest.New()
	ctx := context.Background()

	existing := newTestIP(10, 1, "192.168.1.50", "server01")

	input := UpdateIPInput{
		ID:        10,
		IPAddress: "192.168.1.60",
		Status:    entity.StatusAssigned,
		Hostname:  "server01",
	}

	conflict := errors.NewConflictError("ip", "ip address is already allocated in this subnet")
	mockIPRepo.EXPECT().FindByID(ctx, 10).Return(existing, nil).Once()
	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()
	mockIPRepo.EXPECT().ExistsInSubnet(ctx, 1, "192.168.1.60").Return(false, nil).Once()
	mockIPRepo.EXPECT().Update(ctx, mock.MatchedBy(func(ip *entity.IP) bool {
		return ip.ID == 10 && ip.IPAddress == "192.168.1.60"
	})).Return(conflict).Once()

	useCase := NewUpdateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	conflictErr := &errors.ConflictError{}
	require.ErrorAs(t, err, &conflictErr)

	requireNoAuditEvent(t, rec)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateIPUseCase_StatusTransition(t *testing.T) {
	tests := []struct {
		name string
		from entity.AllocationStatus
		to   entity.AllocationStatus
	}{
		{
			name: "assigned to reserved",
			from: entity.StatusAssigned,
			to:   entity.StatusReserved,
		},
		{
			name: "reserved to assigned",
			from: entity.StatusReserved,
			to:   entity.StatusAssigned,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockIPRepo := mocks.NewIPRepositoryMock(t)
			mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
			calculator := service.NewIPCalculator()
			rec := audittest.New()
			ctx := context.Background()

			existing := newTestIP(10, 1, "192.168.1.50", "server01")
			existing.Status = tt.from

			input := UpdateIPInput{
				ID:        10,
				IPAddress: "192.168.1.50",
				Status:    tt.to,
				Hostname:  "server01",
			}

			mockIPRepo.EXPECT().FindByID(ctx, 10).Return(existing, nil).Once()
			mockIPRepo.EXPECT().Update(ctx, mock.MatchedBy(func(ip *entity.IP) bool {
				return ip.ID == 10 && ip.Status == tt.to
			})).Return(nil).Once()

			useCase := NewUpdateIPUseCase(mockIPRepo, mockSubnetRepo, calculator, rec.Recorder)

			output, err := useCase.Execute(ctx, input)

			require.NoError(t, err)
			require.Equal(t, tt.to, output.IP.Status)

			event := requireSingleAuditEvent(t, rec, entity.AuditUpdate, entity.AuditIP, 10)
			require.Equal(t, tt.from, decodeIPSnapshot(t, event.Before).Status)
			require.Equal(t, tt.to, decodeIPSnapshot(t, event.After).Status)

			mockIPRepo.AssertExpectations(t)
			mockSubnetRepo.AssertExpectations(t)
		})
	}
}
