package ip

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestListIPUseCase_AllSubnets(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	allocations := []*entity.IP{
		newTestIP(1, 1, "192.168.1.10", "server01"),
		newTestIP(2, 2, "10.0.0.10", "server02"),
	}

	mockIPRepo.EXPECT().FindAll(ctx, 10, 0).Return(allocations, int64(2), nil).Once()
	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()
	mockSubnetRepo.EXPECT().FindByID(ctx, 2).Return(newTestSubnet(2, "10.0.0.0", 24), nil).Once()

	useCase := NewListIPUseCase(mockIPRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, ListIPInput{Page: 1, Limit: 10})

	require.NoError(t, err)
	require.NotNil(t, output)
	require.Len(t, output.IPs, 2)
	require.Equal(t, 2, output.Total)

	require.Equal(t, 1, output.IPs[0].Allocation.ID)
	require.Equal(t, "192.168.1.10", output.IPs[0].Allocation.IPAddress)
	require.Equal(t, 1, output.IPs[0].Subnet.ID)

	require.Equal(t, 2, output.IPs[1].Allocation.ID)
	require.Equal(t, "10.0.0.10", output.IPs[1].Allocation.IPAddress)
	require.Equal(t, 2, output.IPs[1].Subnet.ID)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestListIPUseCase_FindBySubnet(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	allocations := []*entity.IP{
		newTestIP(1, 5, "192.168.1.10", "server01"),
	}

	mockIPRepo.EXPECT().FindBySubnetID(ctx, 5, 10, 0).Return(allocations, int64(1), nil).Once()
	mockSubnetRepo.EXPECT().FindByID(ctx, 5).Return(newTestSubnet(5, "192.168.1.0", 24), nil).Once()

	useCase := NewListIPUseCase(mockIPRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, ListIPInput{SubnetID: 5, Page: 1, Limit: 10})

	require.NoError(t, err)
	require.Len(t, output.IPs, 1)
	require.Equal(t, 1, output.Total)
	require.Equal(t, 5, output.IPs[0].Subnet.ID)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestListIPUseCase_CachesSubnetLookups(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	allocations := []*entity.IP{
		newTestIP(1, 1, "192.168.1.10", "server01"),
		newTestIP(2, 1, "192.168.1.11", "server02"),
		newTestIP(3, 1, "192.168.1.12", "server03"),
	}

	mockIPRepo.EXPECT().FindAll(ctx, 10, 0).Return(allocations, int64(3), nil).Once()
	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()

	useCase := NewListIPUseCase(mockIPRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, ListIPInput{Page: 1, Limit: 10})

	require.NoError(t, err)
	require.Len(t, output.IPs, 3)

	require.Same(t, output.IPs[0].Subnet, output.IPs[1].Subnet)
	require.Same(t, output.IPs[1].Subnet, output.IPs[2].Subnet)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestListIPUseCase_Pagination(t *testing.T) {
	tests := []struct {
		name           string
		page           int
		limit          int
		expectedOffset int
	}{
		{
			name:           "first page starts at zero",
			page:           1,
			limit:          10,
			expectedOffset: 0,
		},
		{
			name:           "second page skips one page",
			page:           2,
			limit:          10,
			expectedOffset: 10,
		},
		{
			name:           "third page with small limit",
			page:           3,
			limit:          2,
			expectedOffset: 4,
		},
		{
			name:           "page zero is normalized to the first page",
			page:           0,
			limit:          10,
			expectedOffset: 0,
		},
		{
			name:           "negative page is normalized to the first page",
			page:           -7,
			limit:          10,
			expectedOffset: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockIPRepo := mocks.NewIPRepositoryMock(t)
			mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
			ctx := context.Background()

			mockIPRepo.EXPECT().FindAll(ctx, tt.limit, tt.expectedOffset).
				Return([]*entity.IP{}, int64(0), nil).Once()

			useCase := NewListIPUseCase(mockIPRepo, mockSubnetRepo)

			output, err := useCase.Execute(ctx, ListIPInput{Page: tt.page, Limit: tt.limit})

			require.NoError(t, err)
			require.NotNil(t, output)

			mockIPRepo.AssertExpectations(t)
		})
	}
}

func TestListIPUseCase_NormalizesLimit(t *testing.T) {
	tests := []struct {
		name          string
		limit         int
		expectedLimit int
	}{
		{
			name:          "zero falls back to the default",
			limit:         0,
			expectedLimit: 10,
		},
		{
			name:          "negative falls back to the default",
			limit:         -5,
			expectedLimit: 10,
		},
		{
			name:          "above the maximum falls back to the default",
			limit:         101,
			expectedLimit: 10,
		},
		{
			name:          "far above the maximum falls back to the default",
			limit:         100000,
			expectedLimit: 10,
		},
		{
			name:          "the maximum itself is kept",
			limit:         100,
			expectedLimit: 100,
		},
		{
			name:          "one is kept",
			limit:         1,
			expectedLimit: 1,
		},
		{
			name:          "a value inside the range is kept",
			limit:         25,
			expectedLimit: 25,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockIPRepo := mocks.NewIPRepositoryMock(t)
			mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
			ctx := context.Background()

			mockIPRepo.EXPECT().FindAll(ctx, tt.expectedLimit, 0).
				Return([]*entity.IP{}, int64(0), nil).Once()

			useCase := NewListIPUseCase(mockIPRepo, mockSubnetRepo)

			output, err := useCase.Execute(ctx, ListIPInput{Page: 1, Limit: tt.limit})

			require.NoError(t, err)
			require.NotNil(t, output)

			mockIPRepo.AssertExpectations(t)
		})
	}
}

func TestListIPUseCase_OffsetUsesNormalizedLimit(t *testing.T) {
	tests := []struct {
		name           string
		page           int
		limit          int
		expectedLimit  int
		expectedOffset int
	}{
		{
			name:           "second page with zero limit",
			page:           2,
			limit:          0,
			expectedLimit:  10,
			expectedOffset: 10,
		},
		{
			name:           "third page with oversized limit",
			page:           3,
			limit:          500,
			expectedLimit:  10,
			expectedOffset: 20,
		},
		{
			name:           "second page at the maximum limit",
			page:           2,
			limit:          100,
			expectedLimit:  100,
			expectedOffset: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockIPRepo := mocks.NewIPRepositoryMock(t)
			mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
			ctx := context.Background()

			mockIPRepo.EXPECT().FindAll(ctx, tt.expectedLimit, tt.expectedOffset).
				Return([]*entity.IP{}, int64(0), nil).Once()

			useCase := NewListIPUseCase(mockIPRepo, mockSubnetRepo)

			output, err := useCase.Execute(ctx, ListIPInput{Page: tt.page, Limit: tt.limit})

			require.NoError(t, err)
			require.NotNil(t, output)

			mockIPRepo.AssertExpectations(t)
		})
	}
}

func TestListIPUseCase_NormalizesLimitWhenFindBySubnet(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	mockIPRepo.EXPECT().FindBySubnetID(ctx, 5, 10, 0).
		Return([]*entity.IP{}, int64(0), nil).Once()

	useCase := NewListIPUseCase(mockIPRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, ListIPInput{SubnetID: 5, Page: 1, Limit: 0})

	require.NoError(t, err)
	require.NotNil(t, output)

	mockIPRepo.AssertExpectations(t)
}

func TestListIPUseCase_EmptyList(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	mockIPRepo.EXPECT().FindAll(ctx, 10, 0).Return([]*entity.IP{}, int64(0), nil).Once()

	useCase := NewListIPUseCase(mockIPRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, ListIPInput{Page: 1, Limit: 10})

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.IPs, "should be an empty slice, not nil")
	require.Empty(t, output.IPs)
	require.Equal(t, 0, output.Total)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestListIPUseCase_TotalIsIndependentOfPageSize(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	allocations := []*entity.IP{
		newTestIP(1, 1, "192.168.1.10", "server01"),
		newTestIP(2, 1, "192.168.1.11", "server02"),
	}

	mockIPRepo.EXPECT().FindAll(ctx, 2, 0).Return(allocations, int64(57), nil).Once()
	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(newTestSubnet(1, "192.168.1.0", 24), nil).Once()

	useCase := NewListIPUseCase(mockIPRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, ListIPInput{Page: 1, Limit: 2})

	require.NoError(t, err)
	require.Len(t, output.IPs, 2)
	require.Equal(t, 57, output.Total)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}

func TestListIPUseCase_FindAllError(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	dbError := errors.NewInternalError("failed to find ip allocations", nil)
	mockIPRepo.EXPECT().FindAll(ctx, 10, 0).Return(nil, int64(0), dbError).Once()

	useCase := NewListIPUseCase(mockIPRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, ListIPInput{Page: 1, Limit: 10})

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	mockIPRepo.AssertExpectations(t)
}

func TestListIPUseCase_FindBySubnetIDError(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	dbError := errors.NewInternalError("failed to find ip allocations", nil)
	mockIPRepo.EXPECT().FindBySubnetID(ctx, 5, 10, 0).Return(nil, int64(0), dbError).Once()

	useCase := NewListIPUseCase(mockIPRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, ListIPInput{SubnetID: 5, Page: 1, Limit: 10})

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	mockIPRepo.AssertExpectations(t)
}

func TestListIPUseCase_SubnetLookupError(t *testing.T) {
	mockIPRepo := mocks.NewIPRepositoryMock(t)
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	allocations := []*entity.IP{
		newTestIP(1, 1, "192.168.1.10", "server01"),
	}

	notFoundErr := errors.NewNotFoundError(1, "subnet")
	mockIPRepo.EXPECT().FindAll(ctx, 10, 0).Return(allocations, int64(1), nil).Once()
	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(nil, notFoundErr).Once()

	useCase := NewListIPUseCase(mockIPRepo, mockSubnetRepo)

	output, err := useCase.Execute(ctx, ListIPInput{Page: 1, Limit: 10})

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, notFoundErr, err)

	mockIPRepo.AssertExpectations(t)
	mockSubnetRepo.AssertExpectations(t)
}
