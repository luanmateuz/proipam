package organization

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	ipamerrors "github.com/luanmateuz/proipam/pkg/errors"
)

func TestListOrganizationUseCase_AllOrganizations(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	expectedOrganizations := []*entity.Organization{
		{
			ID:          1,
			Name:        "Test Organization A",
			Code:        "TEST-ORG-A",
			Description: "Organization A",
			Contact:     "test@organizationa",
			Active:      true,
			CreatedAt:   time.Now().Add(-12 * time.Hour),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          2,
			Name:        "Test Organization B",
			Code:        "TEST-ORG-B",
			Description: "Organization B",
			Contact:     "test@organizationb",
			Active:      true,
			CreatedAt:   time.Now().Add(-24 * time.Hour),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          3,
			Name:        "Test Organization C",
			Code:        "TEST-ORG-C",
			Description: "Organization C",
			Contact:     "test@organizationc",
			Active:      false,
			CreatedAt:   time.Now().Add(-48 * time.Hour),
			UpdatedAt:   time.Now().Add(-12 * time.Hour),
		},
	}

	input := ListOrganizationInput{
		ActiveOnly: false,
		Page:       1,
		Limit:      10,
	}

	mockOrgRepo.EXPECT().FindAll(ctx, 10, 0).Return(expectedOrganizations, int64(3), nil).Once()

	useCase := NewListOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	require.Equal(t, 3, output.Total)
	require.Len(t, output.Organizations, 3)

	require.Equal(t, "Test Organization A", output.Organizations[0].Name)
	require.Equal(t, "TEST-ORG-A", output.Organizations[0].Code)
	require.True(t, output.Organizations[0].Active)

	require.Equal(t, "Test Organization C", output.Organizations[2].Name)
	require.Equal(t, "TEST-ORG-C", output.Organizations[2].Code)
	require.False(t, output.Organizations[2].Active)

	mockOrgRepo.AssertExpectations(t)
}

func TestListOrganizationUseCase_ActiveOnlyOrganizations(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	expectedOrganizations := []*entity.Organization{
		{
			ID:          1,
			Name:        "Test Organization A",
			Code:        "TEST-ORG-A",
			Description: "Organization A",
			Contact:     "test@organizationa",
			Active:      true,
			CreatedAt:   time.Now().Add(-12 * time.Hour),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          2,
			Name:        "Test Organization B",
			Code:        "TEST-ORG-B",
			Description: "Organization B",
			Contact:     "test@organizationb",
			Active:      true,
			CreatedAt:   time.Now().Add(-24 * time.Hour),
			UpdatedAt:   time.Now(),
		},
	}

	input := ListOrganizationInput{
		ActiveOnly: true,
		Page:       1,
		Limit:      10,
	}

	mockOrgRepo.EXPECT().FindAllActive(ctx, 10, 0).Return(expectedOrganizations, int64(2), nil).Once()

	useCase := NewListOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	require.Equal(t, 2, output.Total)
	require.Len(t, output.Organizations, 2)
	require.Equal(t, expectedOrganizations, output.Organizations)

	for _, org := range output.Organizations {
		require.True(t, org.Active, "all organizations shoul be active")
	}

	mockOrgRepo.AssertExpectations(t)
}

func TestListOrganizationUseCase_EmptyList(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	emptyList := []*entity.Organization{}

	input := ListOrganizationInput{
		ActiveOnly: false,
		Page:       1,
		Limit:      10,
	}

	mockOrgRepo.EXPECT().FindAll(ctx, 10, 0).Return(emptyList, int64(0), nil).Once()

	useCase := NewListOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	require.Equal(t, 0, output.Total)
	require.Empty(t, output.Organizations)

	mockOrgRepo.AssertExpectations(t)
}

func TestListOrganizationUseCase_ActiveEmptyList(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	emptyList := []*entity.Organization{}

	input := ListOrganizationInput{
		ActiveOnly: true,
		Page:       1,
		Limit:      10,
	}

	mockOrgRepo.EXPECT().FindAllActive(ctx, 10, 0).Return(emptyList, int64(0), nil).Once()

	useCase := NewListOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	require.Equal(t, 0, output.Total)
	require.Empty(t, output.Organizations)

	mockOrgRepo.AssertExpectations(t)
}

func TestListOrganizationUseCase_AllOrganizationsError(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	dbError := ipamerrors.NewInternalError("failed to find organizations", nil)

	input := ListOrganizationInput{
		ActiveOnly: false,
		Page:       1,
		Limit:      10,
	}

	mockOrgRepo.EXPECT().FindAll(ctx, 10, 0).Return(nil, int64(0), dbError).Once()

	useCase := NewListOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	mockOrgRepo.AssertExpectations(t)
}

func TestListOrganizationUseCase_ActiveOnlyOrganizationsError(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	dbError := ipamerrors.NewInternalError("failed to find active organizations", nil)

	input := ListOrganizationInput{
		ActiveOnly: true,
		Page:       1,
		Limit:      10,
	}

	mockOrgRepo.EXPECT().FindAllActive(ctx, 10, 0).Return(nil, int64(0), dbError).Once()

	useCase := NewListOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	mockOrgRepo.AssertExpectations(t)
}

func TestListOrganizationUseCase_PaginationFirstPage(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	// simulate a database with 25 organizations, returning first 10
	firstPageOrgs := make([]*entity.Organization, 10)
	for i := range 10 {
		firstPageOrgs[i] = &entity.Organization{
			ID:          i + 1,
			Name:        "Organization " + string(rune('A'+i)),
			Code:        "ORG-" + string(rune('A'+i)),
			Description: "Test Organization",
			Active:      true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
	}

	input := ListOrganizationInput{
		ActiveOnly: false,
		Page:       1,
		Limit:      10,
	}

	mockOrgRepo.EXPECT().FindAll(ctx, 10, 0).Return(firstPageOrgs, int64(25), nil).Once()

	useCase := NewListOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	require.Equal(t, 25, output.Total)
	require.Len(t, output.Organizations, 10)
	require.Equal(t, "Organization A", output.Organizations[0].Name)

	mockOrgRepo.AssertExpectations(t)
}

func TestListOrganizationUseCase_PaginationSecondPage(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	secondPageOrgs := make([]*entity.Organization, 10)
	for i := range 10 {
		secondPageOrgs[i] = &entity.Organization{
			ID:          i + 11,
			Name:        "Organization " + string(rune('K'+i)),
			Code:        "ORG-" + string(rune('K'+i)),
			Description: "Test Organization",
			Active:      true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
	}

	input := ListOrganizationInput{
		ActiveOnly: false,
		Page:       2,
		Limit:      10,
	}

	mockOrgRepo.EXPECT().FindAll(ctx, 10, 10).Return(secondPageOrgs, int64(25), nil).Once()

	useCase := NewListOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	require.Equal(t, 25, output.Total)
	require.Len(t, output.Organizations, 10)
	require.Equal(t, "Organization K", output.Organizations[0].Name)

	mockOrgRepo.AssertExpectations(t)
}

func TestListOrganizationUseCase_PaginationDefaultsToPageOne(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	expectedOrganizations := []*entity.Organization{
		{
			ID:        1,
			Name:      "Test Organization",
			Code:      "TEST-ORG",
			Active:    true,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	input := ListOrganizationInput{
		ActiveOnly: false,
		Page:       0, // Invalid page (should default to 1)
		Limit:      10,
	}

	mockOrgRepo.EXPECT().FindAll(ctx, 10, 0).Return(expectedOrganizations, int64(1), nil).Once()

	useCase := NewListOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	require.Equal(t, 1, output.Total)
	require.Len(t, output.Organizations, 1)

	mockOrgRepo.AssertExpectations(t)
}
