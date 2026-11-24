package organization

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	ipamerrors "github.com/luanmateuz/proipam/pkg/errors"
)

func TestUpdateOrganizationUseCase_Success(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	existingOrganization := &entity.Organization{
		ID:          1,
		Name:        "Test Organization",
		Code:        "TEST-ORG",
		Description: "Test organization description",
		Contact:     "test@organization.com",
		Active:      true,
		CreatedAt:   time.Now().Add(-12 * time.Hour),
		UpdatedAt:   time.Now().Add(-1 * time.Hour),
	}

	input := UpdateOrganizationInput{
		ID:          1,
		Name:        "Test Org Update",
		Code:        "TEST-ORG",
		Description: "Description updated",
		Contact:     "updated@organization.com",
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(existingOrganization, nil).Once()
	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 1).Return(false, nil).Once()

	mockOrgRepo.EXPECT().
		Update(ctx, mock.MatchedBy(func(org *entity.Organization) bool {
			return org.ID == 1 && org.Name == "Test Org Update" && org.Code == "TEST-ORG" && org.Description == "Description updated" && org.Contact == "updated@organization.com"
		})).Return(nil).Once()

	useCase := NewUpdateOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Organization)

	mockOrgRepo.AssertExpectations(t)
}

func TestUpdateOrganizationUseCase_Error(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	dbError := ipamerrors.NewInternalError("failed to update organization", nil)

	existingOrganization := &entity.Organization{
		ID:          1,
		Name:        "Test Organization",
		Code:        "TEST-ORG",
		Description: "Test organization description",
		Contact:     "test@organization.com",
		Active:      true,
		CreatedAt:   time.Now().Add(-12 * time.Hour),
		UpdatedAt:   time.Now().Add(-1 * time.Hour),
	}

	input := UpdateOrganizationInput{
		ID:          1,
		Name:        "Test Org Update",
		Code:        "TEST-ORG",
		Description: "Description updated",
		Contact:     "updated@organization.com",
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(existingOrganization, nil).Once()
	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 1).Return(false, nil).Once()

	mockOrgRepo.EXPECT().Update(ctx, mock.Anything).Return(dbError).Once()

	useCase := NewUpdateOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.ErrorIs(t, dbError, err)
	require.ErrorAs(t, err, &dbError)

	mockOrgRepo.AssertExpectations(t)
}

func TestUpdateOrganizationUseCase_NotFound(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	notFoundError := ipamerrors.NewNotFoundError(1, "organization")

	input := UpdateOrganizationInput{
		ID:          1,
		Name:        "Test Org Update",
		Code:        "TEST-ORG",
		Description: "Description updated",
		Contact:     "updated@organization.com",
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(nil, notFoundError).Once()
	useCase := NewUpdateOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.ErrorIs(t, notFoundError, err)

	require.ErrorAs(t, err, &notFoundError)

	mockOrgRepo.AssertExpectations(t)
}

func TestUpdateOrganizationUseCase_UpdateCode(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	existingOrganization := &entity.Organization{
		ID:          1,
		Name:        "Test Organization",
		Code:        "TEST-ORG",
		Description: "Test organization description",
		Contact:     "test@organization.com",
		Active:      true,
		CreatedAt:   time.Now().Add(-12 * time.Hour),
		UpdatedAt:   time.Now().Add(-1 * time.Hour),
	}

	input := UpdateOrganizationInput{
		ID:          1,
		Name:        "Test Org Update",
		Code:        "TEST-UP",
		Description: "Description updated",
		Contact:     "updated@organization.com",
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(existingOrganization, nil).Once()
	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-UP", 1).Return(false, nil).Once()

	mockOrgRepo.EXPECT().
		Update(ctx, mock.MatchedBy(func(org *entity.Organization) bool {
			return org.ID == 1 && org.Name == "Test Org Update" && org.Code == "TEST-UP" && org.Description == "Description updated" && org.Contact == "updated@organization.com"
		})).Return(nil).Once()

	useCase := NewUpdateOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Organization)

	mockOrgRepo.AssertExpectations(t)
}

func TestUpdateOrganizationUseCase_DuplicateCode(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	conflictError := ipamerrors.NewConflictError("organization", "organization with this code already exists")

	existingOrganization1 := &entity.Organization{
		ID:          1,
		Name:        "Test Organization",
		Code:        "TEST-ORG",
		Description: "Test organization description",
		Contact:     "test@organization.com",
		Active:      true,
		CreatedAt:   time.Now().Add(-12 * time.Hour),
		UpdatedAt:   time.Now().Add(-1 * time.Hour),
	}
	input := UpdateOrganizationInput{
		ID:          1,
		Name:        "Test Org 2",
		Code:        "TEST-ORGB",
		Description: "Description org 2",
		Contact:     "org2@organization.com",
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(existingOrganization1, nil).Once()
	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORGB", 1).Return(true, nil).Once()

	useCase := NewUpdateOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, err, conflictError)

	require.ErrorAs(t, err, &conflictError)

	mockOrgRepo.AssertExpectations(t)
}

func TestUpdateOrganizationUseCase_UpdateCodeExistsError(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	dbError := ipamerrors.NewInternalError("failed to check organization code existence", nil)

	existingOrganization1 := &entity.Organization{
		ID:          1,
		Name:        "Test Organization",
		Code:        "TEST-ORG",
		Description: "Test organization description",
		Contact:     "test@organization.com",
		Active:      true,
		CreatedAt:   time.Now().Add(-12 * time.Hour),
		UpdatedAt:   time.Now().Add(-1 * time.Hour),
	}
	input := UpdateOrganizationInput{
		ID:          1,
		Name:        "Test Org 2",
		Code:        "TEST-ORGB",
		Description: "Description org 2",
		Contact:     "org2@organization.com",
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(existingOrganization1, nil).Once()
	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORGB", 1).Return(true, dbError).Once()

	useCase := NewUpdateOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, err, dbError)

	require.ErrorAs(t, err, &dbError)

	mockOrgRepo.AssertExpectations(t)
}

func TestUpdateOrganizationUseCase_DuplicateCodeInAnotherCase(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	ctx := context.Background()

	existing := &entity.Organization{
		ID:        1,
		Name:      "Test",
		Code:      "TEST",
		Active:    true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(existing, nil).Once()
	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 1).Return(true, nil).Once()

	useCase := NewUpdateOrganizationUseCase(mockOrgRepo)

	output, err := useCase.Execute(ctx, UpdateOrganizationInput{
		ID:          1,
		Name:        "Test",
		Code:        "test-org",
		Description: "Description test",
		Contact:     "contact@test.org",
	})

	require.Error(t, err)
	require.Nil(t, output)

	conflictErr := &ipamerrors.ConflictError{}
	require.ErrorAs(t, err, &conflictErr)

	mockOrgRepo.AssertExpectations(t)
}
