package organization

import (
	"context"
	"testing"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	ipamerrors "github.com/luanmateuz/proipam/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCreateOrganizationUseCase_Success(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	input := CreateOrganizationInput{
		Name:        "Test Organization",
		Code:        "TEST-ORG",
		Description: "Description about Organization.",
		Contact:     "test@organization.com",
	}

	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 0).Return(false, nil).Once()

	mockOrgRepo.EXPECT().Create(ctx, mock.MatchedBy(func(org *entity.Organization) bool {
		return org.Name == "Test Organization" && org.Code == "TEST-ORG" && org.Description == "Description about Organization." && org.Contact == "test@organization.com" && org.Active == true
	})).Return(nil).Once()

	useCase := NewCreateOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Organization)
}

func TestCreateOrganizationUseCase_DuplicateCode(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	input := CreateOrganizationInput{
		Name:        "Test Organization",
		Code:        "TEST-ORG",
		Description: "Description about organization",
		Contact:     "test@organization.com",
	}

	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 0).Return(true, nil).Once()

	useCase := NewCreateOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "organization with this code already exists")

	mockOrgRepo.AssertExpectations(t)
}

func TestCreateOrganizationUseCase_EmptyName(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	input := CreateOrganizationInput{
		Name:        "",
		Code:        "TEST-ORG",
		Description: "Description about organization",
		Contact:     "test@organization.com",
	}

	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 0).Return(false, nil).Once()

	useCase := NewCreateOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "name")

	mockOrgRepo.AssertExpectations(t)
}

func TestCreateOrganizationUseCase_EmptyCode(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	input := CreateOrganizationInput{
		Name:        "Test Organization",
		Code:        "",
		Description: "Description about organization",
		Contact:     "test@organization.com",
	}

	mockOrgRepo.EXPECT().ExistsByCode(ctx, "", 0).Return(false, nil).Once()

	useCase := NewCreateOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "code")

	mockOrgRepo.AssertExpectations(t)
}

func TestCreateOrganizationUseCase_CodeNormalization(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	input := CreateOrganizationInput{
		Name:        "Test Organization",
		Code:        "test-org",
		Description: "Description about organization",
		Contact:     "test@organization.com",
	}

	mockOrgRepo.EXPECT().ExistsByCode(ctx, "test-org", 0).Return(false, nil).Once()

	mockOrgRepo.EXPECT().Create(ctx, mock.MatchedBy(func(organization *entity.Organization) bool {
		return organization.Code == "TEST-ORG"
	})).Return(nil).Once()

	useCase := NewCreateOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, "TEST-ORG", output.Organization.Code)

	mockOrgRepo.AssertExpectations(t)
}

func TestCreateOrganizationUseCase_ExistsByCodeError(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	input := CreateOrganizationInput{
		Name:        "Test Organization",
		Code:        "TEST-ORG",
		Description: "Description about organization",
		Contact:     "test@organization.com",
	}

	dbError := ipamerrors.NewInternalError("failed to check organization code existence", nil)

	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 0).Return(false, dbError).Once()

	useCase := NewCreateOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	assert.Nil(t, output)
	assert.Equal(t, dbError, err)

	mockOrgRepo.AssertExpectations(t)
}

func TestCreateOrganizationUseCase_CreateError(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	input := CreateOrganizationInput{
		Name:        "Test Organization",
		Code:        "TEST-ORG",
		Description: "Description about organization",
		Contact:     "test@organization.com",
	}

	dbError := ipamerrors.NewInternalError("failed to create organization", nil)

	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 0).Return(false, nil).Once()
	mockOrgRepo.EXPECT().Create(ctx, mock.Anything).Return(dbError).Once()

	useCase := NewCreateOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	assert.Nil(t, output)
	assert.Equal(t, dbError, err)

	mockOrgRepo.AssertExpectations(t)
}
