package ip

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func ipAddressesOf(addresses []service.SubnetIPAddress) []string {
	values := make([]string, 0, len(addresses))
	for _, address := range addresses {
		values = append(values, address.IPAddress)
	}

	return values
}

func findSubnetIPAddress(t *testing.T, addresses []service.SubnetIPAddress, ipAddress string) service.SubnetIPAddress {
	t.Helper()

	for _, address := range addresses {
		if address.IPAddress == ipAddress {
			return address
		}
	}

	require.Failf(t, "ip address not listed", "%s is not part of the listed page", ipAddress)

	return service.SubnetIPAddress{}
}

// containsAllExcept reports whether ipAddresses includes every wanted address and none of the excluded ones.
func containsAllExcept(ipAddresses, wanted, excluded []string) bool {
	for _, address := range wanted {
		if !slices.Contains(ipAddresses, address) {
			return false
		}
	}

	for _, address := range excluded {
		if slices.Contains(ipAddresses, address) {
			return false
		}
	}

	return true
}

func TestListSubnetIPsUseCase_MergesAllocationsAndDiscovery(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockDiscoveryRepo := mocks.NewDiscoveryRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	subnet := newTestSubnet(7, "192.168.1.0", 24)

	assigned := newTestIP(20, 7, "192.168.1.2", "server02")
	reserved := newTestIP(30, 7, "192.168.1.3", "gateway")
	reserved.Status = entity.StatusReserved

	discoveredAt := time.Now().Add(-time.Hour)
	discovered := map[string]*entity.IPDiscovery{
		"192.168.1.3": {SubnetID: 7, IPAddress: "192.168.1.3", Responded: true, RTT: time.Millisecond, DiscoveredAt: discoveredAt},
		"192.168.1.5": {SubnetID: 7, IPAddress: "192.168.1.5", Responded: true, RTT: 2 * time.Millisecond, DiscoveredAt: discoveredAt},
	}

	pageMatcher := mock.MatchedBy(func(ipAddresses []string) bool {
		return containsAllExcept(ipAddresses,
			[]string{"192.168.1.2", "192.168.1.3", "192.168.1.4", "192.168.1.5"},
			[]string{"192.168.1.0", "192.168.1.255"},
		)
	})

	var allocationLookup, discoveryLookup []string

	mockSubnetRepo.EXPECT().FindByID(ctx, 7).Return(subnet, nil).Once()
	mockIPRepo.EXPECT().FindBySubnetIDAndIPAddresses(ctx, 7, pageMatcher).
		Run(func(_ context.Context, _ int, ipAddresses []string) {
			allocationLookup = ipAddresses
		}).
		Return([]*entity.IP{assigned, reserved}, nil).Once()
	mockDiscoveryRepo.EXPECT().FindBySubnetIDAndIPAddresses(ctx, 7, pageMatcher).
		Run(func(_ context.Context, _ int, ipAddresses []string) {
			discoveryLookup = ipAddresses
		}).
		Return(discovered, nil).Once()

	useCase := NewListSubnetIPsUseCase(mockIPRepo, mockSubnetRepo, mockDiscoveryRepo, calculator)

	output, err := useCase.Execute(ctx, ListSubnetIPsInput{SubnetID: 7, Page: 1, Limit: 10})

	require.NoError(t, err)
	require.NotNil(t, output)
	require.Same(t, subnet, output.Subnet)
	require.Equal(t, 1, output.Page)
	require.Equal(t, 10, output.Limit)

	listed := ipAddressesOf(output.IPAddresses)
	require.Equal(t, listed, allocationLookup)
	require.Equal(t, listed, discoveryLookup)
	require.NotContains(t, listed, "192.168.1.0")

	assignedAddress := findSubnetIPAddress(t, output.IPAddresses, "192.168.1.2")
	require.Equal(t, entity.StatusAssigned, assignedAddress.Status)
	require.Same(t, assigned, assignedAddress.Allocation)
	require.Nil(t, assignedAddress.Discovery)
	require.False(t, assignedAddress.Unmanaged())

	reservedAddress := findSubnetIPAddress(t, output.IPAddresses, "192.168.1.3")
	require.Equal(t, entity.StatusReserved, reservedAddress.Status)
	require.Same(t, reserved, reservedAddress.Allocation)
	require.Same(t, discovered["192.168.1.3"], reservedAddress.Discovery)
	require.False(t, reservedAddress.Unmanaged())

	freeAddress := findSubnetIPAddress(t, output.IPAddresses, "192.168.1.4")
	require.Equal(t, entity.StatusAvailable, freeAddress.Status)
	require.Nil(t, freeAddress.Allocation)
	require.Nil(t, freeAddress.Discovery)
	require.False(t, freeAddress.Unmanaged())

	unmanagedAddress := findSubnetIPAddress(t, output.IPAddresses, "192.168.1.5")
	require.Equal(t, entity.StatusAvailable, unmanagedAddress.Status)
	require.Nil(t, unmanagedAddress.Allocation)
	require.Same(t, discovered["192.168.1.5"], unmanagedAddress.Discovery)
	require.True(t, unmanagedAddress.Unmanaged())

	for _, address := range output.IPAddresses {
		switch address.IPAddress {
		case "192.168.1.2", "192.168.1.3", "192.168.1.5":
			continue
		}

		require.Equal(t, entity.StatusAvailable, address.Status, address.IPAddress)
		require.Nil(t, address.Allocation, address.IPAddress)
		require.Nil(t, address.Discovery, address.IPAddress)
	}

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
	mockDiscoveryRepo.AssertExpectations(t)
}

func TestListSubnetIPsUseCase_ExcludesNetworkAndBroadcast(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockDiscoveryRepo := mocks.NewDiscoveryRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	subnet := newTestSubnet(3, "10.0.0.0", 29)
	usable := []string{"10.0.0.1", "10.0.0.2", "10.0.0.3", "10.0.0.4", "10.0.0.5", "10.0.0.6"}

	mockSubnetRepo.EXPECT().FindByID(ctx, 3).Return(subnet, nil).Once()
	mockIPRepo.EXPECT().FindBySubnetIDAndIPAddresses(ctx, 3, usable).Return([]*entity.IP{}, nil).Once()
	mockDiscoveryRepo.EXPECT().FindBySubnetIDAndIPAddresses(ctx, 3, usable).Return(map[string]*entity.IPDiscovery{}, nil).Once()

	useCase := NewListSubnetIPsUseCase(mockIPRepo, mockSubnetRepo, mockDiscoveryRepo, calculator)

	output, err := useCase.Execute(ctx, ListSubnetIPsInput{SubnetID: 3, Page: 1, Limit: 10})

	require.NoError(t, err)
	require.NotNil(t, output)
	require.Equal(t, usable, ipAddressesOf(output.IPAddresses))

	for _, address := range output.IPAddresses {
		require.Equal(t, entity.StatusAvailable, address.Status)
		require.Nil(t, address.Allocation)
		require.Nil(t, address.Discovery)
	}

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
	mockDiscoveryRepo.AssertExpectations(t)
}

func TestListSubnetIPsUseCase_LastPageExcludesBroadcast(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockDiscoveryRepo := mocks.NewDiscoveryRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	subnet := newTestSubnet(1, "192.168.1.0", 24)

	lastPageMatcher := mock.MatchedBy(func(ipAddresses []string) bool {
		return containsAllExcept(ipAddresses, []string{"192.168.1.254"}, []string{"192.168.1.255"})
	})

	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(subnet, nil).Once()
	mockIPRepo.EXPECT().FindBySubnetIDAndIPAddresses(ctx, 1, lastPageMatcher).Return([]*entity.IP{}, nil).Once()
	mockDiscoveryRepo.EXPECT().FindBySubnetIDAndIPAddresses(ctx, 1, lastPageMatcher).Return(map[string]*entity.IPDiscovery{}, nil).Once()

	useCase := NewListSubnetIPsUseCase(mockIPRepo, mockSubnetRepo, mockDiscoveryRepo, calculator)

	output, err := useCase.Execute(ctx, ListSubnetIPsInput{SubnetID: 1, Page: 26, Limit: 10})

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotEmpty(t, output.IPAddresses)

	listed := ipAddressesOf(output.IPAddresses)
	require.NotContains(t, listed, "192.168.1.255")
	require.Equal(t, "192.168.1.254", listed[len(listed)-1])

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
	mockDiscoveryRepo.AssertExpectations(t)
}

func TestListSubnetIPsUseCase_PageBeyondSubnetIsEmpty(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockDiscoveryRepo := mocks.NewDiscoveryRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	subnet := newTestSubnet(1, "192.168.1.0", 24)

	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(subnet, nil).Once()

	useCase := NewListSubnetIPsUseCase(mockIPRepo, mockSubnetRepo, mockDiscoveryRepo, calculator)

	output, err := useCase.Execute(ctx, ListSubnetIPsInput{SubnetID: 1, Page: 30, Limit: 10})

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.IPAddresses)
	require.Empty(t, output.IPAddresses)
	require.Equal(t, 30, output.Page)
	require.Equal(t, 10, output.Limit)

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
	mockDiscoveryRepo.AssertExpectations(t)
}

func TestListSubnetIPsUseCase_SubnetNotFound(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockDiscoveryRepo := mocks.NewDiscoveryRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	notFoundErr := errors.NewNotFoundError(999, "subnet")
	mockSubnetRepo.EXPECT().FindByID(ctx, 999).Return(nil, notFoundErr).Once()

	useCase := NewListSubnetIPsUseCase(mockIPRepo, mockSubnetRepo, mockDiscoveryRepo, calculator)

	output, err := useCase.Execute(ctx, ListSubnetIPsInput{SubnetID: 999, Page: 1, Limit: 10})

	require.Error(t, err)
	require.Nil(t, output)

	notFound := &errors.NotFoundError{}
	require.ErrorAs(t, err, &notFound)
	require.Equal(t, 999, notFound.ID)
	require.Equal(t, "subnet", notFound.Resource)

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
	mockDiscoveryRepo.AssertExpectations(t)
}

func TestListSubnetIPsUseCase_AllocationLookupError(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockDiscoveryRepo := mocks.NewDiscoveryRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	subnet := newTestSubnet(3, "10.0.0.0", 29)
	usable := []string{"10.0.0.1", "10.0.0.2", "10.0.0.3", "10.0.0.4", "10.0.0.5", "10.0.0.6"}

	dbError := errors.NewInternalError("failed to find ip allocations", nil)
	mockSubnetRepo.EXPECT().FindByID(ctx, 3).Return(subnet, nil).Once()
	mockIPRepo.EXPECT().FindBySubnetIDAndIPAddresses(ctx, 3, usable).Return(nil, dbError).Once()

	useCase := NewListSubnetIPsUseCase(mockIPRepo, mockSubnetRepo, mockDiscoveryRepo, calculator)

	output, err := useCase.Execute(ctx, ListSubnetIPsInput{SubnetID: 3, Page: 1, Limit: 10})

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
	mockDiscoveryRepo.AssertExpectations(t)
}

func TestListSubnetIPsUseCase_DiscoveryLookupError(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	mockDiscoveryRepo := mocks.NewDiscoveryRepositoryMock(t)
	calculator := service.NewIPCalculator()
	ctx := context.Background()

	subnet := newTestSubnet(3, "10.0.0.0", 29)
	usable := []string{"10.0.0.1", "10.0.0.2", "10.0.0.3", "10.0.0.4", "10.0.0.5", "10.0.0.6"}

	dbError := errors.NewInternalError("failed to find ip discovery", nil)
	mockSubnetRepo.EXPECT().FindByID(ctx, 3).Return(subnet, nil).Once()
	mockIPRepo.EXPECT().FindBySubnetIDAndIPAddresses(ctx, 3, usable).Return([]*entity.IP{}, nil).Once()
	mockDiscoveryRepo.EXPECT().FindBySubnetIDAndIPAddresses(ctx, 3, usable).Return(nil, dbError).Once()

	useCase := NewListSubnetIPsUseCase(mockIPRepo, mockSubnetRepo, mockDiscoveryRepo, calculator)

	output, err := useCase.Execute(ctx, ListSubnetIPsInput{SubnetID: 3, Page: 1, Limit: 10})

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	mockSubnetRepo.AssertExpectations(t)
	mockIPRepo.AssertExpectations(t)
	mockDiscoveryRepo.AssertExpectations(t)
}

func TestListSubnetIPsUseCase_NormalizesPageAndLimit(t *testing.T) {
	tests := []struct {
		name          string
		page          int
		limit         int
		expectedPage  int
		expectedLimit int
	}{
		{name: "zero page and limit fall back to the defaults", page: 0, limit: 0, expectedPage: 1, expectedLimit: 10},
		{name: "negative page and limit fall back to the defaults", page: -3, limit: -1, expectedPage: 1, expectedLimit: 10},
		{name: "limit above the maximum falls back to the default", page: 1, limit: 101, expectedPage: 1, expectedLimit: 10},
		{name: "the maximum limit is kept", page: 1, limit: 100, expectedPage: 1, expectedLimit: 100},
		{name: "a limit inside the range is kept", page: 1, limit: 25, expectedPage: 1, expectedLimit: 25},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockIPRepo := mocks.NewIPRepositoryMock(t)
			mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
			mockDiscoveryRepo := mocks.NewDiscoveryRepositoryMock(t)
			calculator := service.NewIPCalculator()
			ctx := context.Background()

			subnet := newTestSubnet(3, "10.0.0.0", 29)
			usable := []string{"10.0.0.1", "10.0.0.2", "10.0.0.3", "10.0.0.4", "10.0.0.5", "10.0.0.6"}

			mockSubnetRepo.EXPECT().FindByID(ctx, 3).Return(subnet, nil).Once()
			mockIPRepo.EXPECT().FindBySubnetIDAndIPAddresses(ctx, 3, usable).Return([]*entity.IP{}, nil).Once()
			mockDiscoveryRepo.EXPECT().FindBySubnetIDAndIPAddresses(ctx, 3, usable).Return(map[string]*entity.IPDiscovery{}, nil).Once()

			useCase := NewListSubnetIPsUseCase(mockIPRepo, mockSubnetRepo, mockDiscoveryRepo, calculator)

			output, err := useCase.Execute(ctx, ListSubnetIPsInput{SubnetID: 3, Page: tt.page, Limit: tt.limit})

			require.NoError(t, err)
			require.NotNil(t, output)
			require.Equal(t, tt.expectedPage, output.Page)
			require.Equal(t, tt.expectedLimit, output.Limit)
			require.Equal(t, usable, ipAddressesOf(output.IPAddresses))

			mockSubnetRepo.AssertExpectations(t)
			mockIPRepo.AssertExpectations(t)
			mockDiscoveryRepo.AssertExpectations(t)
		})
	}
}
