package organization

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/usecase/audit/audittest"
	ipamerrors "github.com/luanmateuz/proipam/pkg/errors"
)

func TestUpdateOrganizationUseCase_Success(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := UpdateOrganizationInput{
		ID:          1,
		Name:        "Test Org Update",
		Code:        "TEST-ORG",
		Description: "Description updated",
		Contact:     "updated@organization.com",
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(newExistingOrganization(), nil).Once()
	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 1).Return(false, nil).Once()

	mockOrgRepo.EXPECT().
		Update(ctx, mock.MatchedBy(func(org *entity.Organization) bool {
			return org.ID == 1 && org.Name == "Test Org Update" && org.Code == "TEST-ORG" && org.Description == "Description updated" && org.Contact == "updated@organization.com"
		})).Return(nil).Once()

	useCase := NewUpdateOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Organization)
	require.Equal(t, "Test Org Update", output.Organization.Name)

	require.Equal(t, 1, rec.Tx.Calls())

	event := requireSingleAuditEvent(t, rec, entity.AuditUpdate, 1)

	before := decodeOrganizationSnapshot(t, event.Before)
	require.Equal(t, "Test Organization", before.Name)
	require.Equal(t, "Test organization description", before.Description)
	require.Equal(t, "test@organization.com", before.Contact)

	after := decodeOrganizationSnapshot(t, event.After)
	require.Equal(t, "Test Org Update", after.Name)
	require.Equal(t, "Description updated", after.Description)
	require.Equal(t, "updated@organization.com", after.Contact)

	mockOrgRepo.AssertExpectations(t)
}

func TestUpdateOrganizationUseCase_Error(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	dbError := ipamerrors.NewInternalError("failed to update organization", nil)

	input := UpdateOrganizationInput{
		ID:          1,
		Name:        "Test Org Update",
		Code:        "TEST-ORG",
		Description: "Description updated",
		Contact:     "updated@organization.com",
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(newExistingOrganization(), nil).Once()
	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 1).Return(false, nil).Once()
	mockOrgRepo.EXPECT().Update(ctx, mock.MatchedBy(func(org *entity.Organization) bool {
		return org.ID == 1 && org.Name == "Test Org Update"
	})).Return(dbError).Once()

	useCase := NewUpdateOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.ErrorIs(t, err, dbError)

	internalErr := &ipamerrors.InternalError{}
	require.ErrorAs(t, err, &internalErr)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}

func TestUpdateOrganizationUseCase_NotFound(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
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

	useCase := NewUpdateOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.ErrorIs(t, err, notFoundError)

	notFound := &ipamerrors.NotFoundError{}
	require.ErrorAs(t, err, &notFound)
	require.Equal(t, 1, notFound.ID)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}

func TestUpdateOrganizationUseCase_UpdateCode(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := UpdateOrganizationInput{
		ID:          1,
		Name:        "Test Org Update",
		Code:        "TEST-UP",
		Description: "Description updated",
		Contact:     "updated@organization.com",
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(newExistingOrganization(), nil).Once()
	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-UP", 1).Return(false, nil).Once()

	mockOrgRepo.EXPECT().
		Update(ctx, mock.MatchedBy(func(org *entity.Organization) bool {
			return org.ID == 1 && org.Name == "Test Org Update" && org.Code == "TEST-UP" && org.Description == "Description updated" && org.Contact == "updated@organization.com"
		})).Return(nil).Once()

	useCase := NewUpdateOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Organization)
	require.Equal(t, "TEST-UP", output.Organization.Code)

	event := requireSingleAuditEvent(t, rec, entity.AuditUpdate, 1)
	require.Equal(t, "TEST-ORG", decodeOrganizationSnapshot(t, event.Before).Code)
	require.Equal(t, "TEST-UP", decodeOrganizationSnapshot(t, event.After).Code)

	mockOrgRepo.AssertExpectations(t)
}

func TestUpdateOrganizationUseCase_DuplicateCode(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	conflictError := ipamerrors.NewConflictError("organization", "organization with this code already exists")

	input := UpdateOrganizationInput{
		ID:          1,
		Name:        "Test Org 2",
		Code:        "TEST-ORGB",
		Description: "Description org 2",
		Contact:     "org2@organization.com",
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(newExistingOrganization(), nil).Once()
	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORGB", 1).Return(true, nil).Once()

	useCase := NewUpdateOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, conflictError, err)

	conflictErr := &ipamerrors.ConflictError{}
	require.ErrorAs(t, err, &conflictErr)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}

func TestUpdateOrganizationUseCase_UpdateCodeExistsError(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	dbError := ipamerrors.NewInternalError("failed to check organization code existence", nil)

	input := UpdateOrganizationInput{
		ID:          1,
		Name:        "Test Org 2",
		Code:        "TEST-ORGB",
		Description: "Description org 2",
		Contact:     "org2@organization.com",
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(newExistingOrganization(), nil).Once()
	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORGB", 1).Return(true, dbError).Once()

	useCase := NewUpdateOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	internalErr := &ipamerrors.InternalError{}
	require.ErrorAs(t, err, &internalErr)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}

func TestUpdateOrganizationUseCase_DuplicateCodeInAnotherCase(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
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

	useCase := NewUpdateOrganizationUseCase(mockOrgRepo, rec.Recorder)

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

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}

func TestUpdateOrganizationUseCase_InvalidInputIsNotPersisted(t *testing.T) {
	testCases := []struct {
		name          string
		input         UpdateOrganizationInput
		normalized    string
		expectedField string
	}{
		{
			name:          "Empty name",
			input:         UpdateOrganizationInput{ID: 1, Name: "", Code: "TEST-ORG"},
			normalized:    "TEST-ORG",
			expectedField: "name",
		},
		{
			name:          "Empty code",
			input:         UpdateOrganizationInput{ID: 1, Name: "Test Organization", Code: "  "},
			normalized:    "",
			expectedField: "code",
		},
		{
			name:          "Code too long",
			input:         UpdateOrganizationInput{ID: 1, Name: "Test Organization", Code: "TEST-ORG-LONG"},
			normalized:    "TEST-ORG-LONG",
			expectedField: "code",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
			rec := audittest.New()
			ctx := context.Background()

			mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(newExistingOrganization(), nil).Once()
			mockOrgRepo.EXPECT().ExistsByCode(ctx, tc.normalized, 1).Return(false, nil).Once()

			useCase := NewUpdateOrganizationUseCase(mockOrgRepo, rec.Recorder)

			output, err := useCase.Execute(ctx, tc.input)

			require.Error(t, err)
			require.Nil(t, output)

			validationErr := &ipamerrors.ValidationError{}
			require.ErrorAs(t, err, &validationErr)
			require.Equal(t, tc.expectedField, validationErr.Field)

			requireNoAuditEvent(t, rec)

			mockOrgRepo.AssertExpectations(t)
		})
	}
}

func TestUpdateOrganizationUseCase_AuditInsertError(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	auditErr := ipamerrors.NewInternalError("failed to insert audit event", nil)
	rec.Repo.FailInsert(auditErr)

	input := UpdateOrganizationInput{
		ID:          1,
		Name:        "Test Org Update",
		Code:        "TEST-ORG",
		Description: "Description updated",
		Contact:     "updated@organization.com",
	}

	mockOrgRepo.EXPECT().FindByID(ctx, 1).Return(newExistingOrganization(), nil).Once()
	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 1).Return(false, nil).Once()
	mockOrgRepo.EXPECT().Update(ctx, mock.MatchedBy(func(org *entity.Organization) bool {
		return org.ID == 1 && org.Name == "Test Org Update"
	})).Return(nil).Once()

	useCase := NewUpdateOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.ErrorIs(t, err, auditErr)

	require.Equal(t, 1, rec.Tx.Calls())
	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}
