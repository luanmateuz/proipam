package organization

import (
	"context"
	"testing"
	"time"

	"github.com/luanmateuz/proipam/internal/domain"
	"github.com/luanmateuz/proipam/internal/mocks"
	ipamerrors "github.com/luanmateuz/proipam/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListOrganizationUseCase_AllOrganizations(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	expectedOrganizations := []*domain.Organization{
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
	}

	mockOrgRepo.EXPECT().FindAll(ctx).Return(expectedOrganizations, nil).Once()

	useCase := NewListOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	assert.Equal(t, 3, output.Total)
	assert.Len(t, output.Organizations, 3)

	assert.Equal(t, "Test Organization A", output.Organizations[0].Name)
	assert.Equal(t, "TEST-ORG-A", output.Organizations[0].Code)
	assert.True(t, output.Organizations[0].Active)

	assert.Equal(t, "Test Organization C", output.Organizations[2].Name)
	assert.Equal(t, "TEST-ORG-C", output.Organizations[2].Code)
	assert.False(t, output.Organizations[2].Active)

	mockOrgRepo.AssertExpectations(t)
}

func TestListOrganizationUseCase_ActiveOnlyOrganizations(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	expectedOrganizations := []*domain.Organization{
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
	}

	mockOrgRepo.EXPECT().FindAllActive(ctx).Return(expectedOrganizations, nil).Once()

	useCase := NewListOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	assert.Equal(t, 2, output.Total)
	assert.Len(t, output.Organizations, 2)
	assert.Equal(t, expectedOrganizations, output.Organizations)

	for _, org := range output.Organizations {
		assert.True(t, org.Active, "all organizations shoul be active")
	}

	mockOrgRepo.AssertExpectations(t)
}

func TestListOrganizationUseCase_EmptyList(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	emptyList := []*domain.Organization{}

	input := ListOrganizationInput{
		ActiveOnly: false,
	}

	mockOrgRepo.EXPECT().FindAll(ctx).Return(emptyList, nil).Once()

	useCase := NewListOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	assert.Equal(t, 0, output.Total)
	assert.Empty(t, output.Organizations)

	mockOrgRepo.AssertExpectations(t)
}

func TestListOrganizationUseCase_ActiveEmptyList(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	emptyList := []*domain.Organization{}

	input := ListOrganizationInput{
		ActiveOnly: true,
	}

	mockOrgRepo.EXPECT().FindAllActive(ctx).Return(emptyList, nil).Once()

	useCase := NewListOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	assert.Equal(t, 0, output.Total)
	assert.Empty(t, output.Organizations)

	mockOrgRepo.AssertExpectations(t)
}

func TestListOrganizationUseCase_AllOrganizationsError(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	dbError := ipamerrors.NewInternalError("failed to find organizations", nil)

	input := ListOrganizationInput{
		ActiveOnly: false,
	}

	mockOrgRepo.EXPECT().FindAll(ctx).Return(nil, dbError).Once()

	useCase := NewListOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	assert.Equal(t, dbError, err)

	mockOrgRepo.AssertExpectations(t)
}

func TestListOrganizationUseCase_ActiveOnlyOrganizationsError(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	dbError := ipamerrors.NewInternalError("failed to find active organizations", nil)

	input := ListOrganizationInput{
		ActiveOnly: true,
	}

	mockOrgRepo.EXPECT().FindAllActive(ctx).Return(nil, dbError).Once()

	useCase := NewListOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	assert.Equal(t, dbError, err)

	mockOrgRepo.AssertExpectations(t)
}
