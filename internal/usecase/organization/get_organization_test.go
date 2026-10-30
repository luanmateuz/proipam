package organization

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestGetOrganizationUseCase_Success(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	expectedOrg := &entity.Organization{
		ID:          1,
		Name:        "Test Organization",
		Code:        "TEST-ORG",
		Description: "An organization for test",
		Active:      true,
		CreatedAt:   time.Now().Add(-24 * time.Hour),
		UpdatedAt:   time.Now(),
	}

	input := GetOrganizationInput{
		ID: 1,
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(expectedOrg, nil).Once()

	useCase := NewGetOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Organization)

	require.Equal(t, expectedOrg.ID, output.Organization.ID)

	require.Equal(t, expectedOrg.Name, output.Organization.Name)
	require.Equal(t, expectedOrg.Code, output.Organization.Code)
	require.Equal(t, expectedOrg.Description, output.Organization.Description)
	require.Equal(t, expectedOrg.Contact, output.Organization.Contact)
	require.Equal(t, expectedOrg.Active, output.Organization.Active)

	mockOrgRepo.AssertExpectations(t)
}

func TestGetOrganizationUseCase_NotFound(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	organizationID := 1

	notFoundErr := errors.NewNotFoundError(organizationID, "organization")

	input := GetOrganizationInput{
		ID: organizationID,
	}

	mockOrgRepo.EXPECT().FindByID(ctx, organizationID).Return(nil, notFoundErr).Once()

	useCase := NewGetOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, notFoundErr, err)
	require.Contains(t, err.Error(), "not found")

	mockOrgRepo.AssertExpectations(t)
}
