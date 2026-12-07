package organization

import (
	"context"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/usecase/audit/audittest"
	ipamerrors "github.com/luanmateuz/proipam/pkg/errors"
)

func TestCreateOrganizationUseCase_Success(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateOrganizationInput{
		Name:        "Test Organization",
		Code:        "TEST-ORG",
		Description: "Description about Organization.",
		Contact:     "test@organization.com",
	}

	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 0).Return(false, nil).Once()

	mockOrgRepo.EXPECT().Create(ctx, mock.MatchedBy(func(org *entity.Organization) bool {
		return org.Name == "Test Organization" && org.Code == "TEST-ORG" && org.Description == "Description about Organization." && org.Contact == "test@organization.com" && org.Active
	})).Run(func(_ context.Context, org *entity.Organization) {
		org.ID = 7
	}).Return(nil).Once()

	useCase := NewCreateOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Organization)
	require.Equal(t, 7, output.Organization.ID)

	require.Equal(t, 1, rec.Tx.Calls())

	event := requireSingleAuditEvent(t, rec, entity.AuditCreate, 7)
	require.Empty(t, event.Before)

	after := decodeOrganizationSnapshot(t, event.After)
	require.Equal(t, 7, after.ID)
	require.Equal(t, "Test Organization", after.Name)
	require.Equal(t, "TEST-ORG", after.Code)
	require.True(t, after.Active)

	mockOrgRepo.AssertExpectations(t)
}

func TestCreateOrganizationUseCase_DuplicateCode(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateOrganizationInput{
		Name:        "Test Organization",
		Code:        "TEST-ORG",
		Description: "Description about organization",
		Contact:     "test@organization.com",
	}

	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 0).Return(true, nil).Once()

	useCase := NewCreateOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Contains(t, err.Error(), "organization with this code already exists")

	conflictErr := &ipamerrors.ConflictError{}
	require.ErrorAs(t, err, &conflictErr)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}

func TestCreateOrganizationUseCase_EmptyName(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateOrganizationInput{
		Name:        "",
		Code:        "TEST-ORG",
		Description: "Description about organization",
		Contact:     "test@organization.com",
	}

	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 0).Return(false, nil).Once()

	useCase := NewCreateOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	validationErr := &ipamerrors.ValidationError{}
	require.ErrorAs(t, err, &validationErr)
	require.Equal(t, "name", validationErr.Field)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}

func TestCreateOrganizationUseCase_EmptyCode(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateOrganizationInput{
		Name:        "Test Organization",
		Code:        "",
		Description: "Description about organization",
		Contact:     "test@organization.com",
	}

	mockOrgRepo.EXPECT().ExistsByCode(ctx, "", 0).Return(false, nil).Once()

	useCase := NewCreateOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	validationErr := &ipamerrors.ValidationError{}
	require.ErrorAs(t, err, &validationErr)
	require.Equal(t, "code", validationErr.Field)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}

func TestCreateOrganizationUseCase_InvalidCodeCharacters(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateOrganizationInput{
		Name:        "Test Organization",
		Code:        "-TEST_ORG",
		Description: "Description about organization",
		Contact:     "test@organization.com",
	}

	mockOrgRepo.EXPECT().ExistsByCode(ctx, "-TEST_ORG", 0).Return(false, nil).Once()

	useCase := NewCreateOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	validationErr := &ipamerrors.ValidationError{}
	require.ErrorAs(t, err, &validationErr)
	require.Equal(t, "code", validationErr.Field)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}

func TestCreateOrganizationUseCase_CodeNormalization(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateOrganizationInput{
		Name:        "Test Organization",
		Code:        "  test-org ",
		Description: "Description about organization",
		Contact:     "test@organization.com",
	}

	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 0).Return(false, nil).Once()

	mockOrgRepo.EXPECT().Create(ctx, mock.MatchedBy(func(organization *entity.Organization) bool {
		return organization.Code == "TEST-ORG"
	})).Return(nil).Once()

	useCase := NewCreateOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.Equal(t, "TEST-ORG", output.Organization.Code)

	event := requireSingleAuditEvent(t, rec, entity.AuditCreate, output.Organization.ID)
	require.Equal(t, "TEST-ORG", decodeOrganizationSnapshot(t, event.After).Code)

	mockOrgRepo.AssertExpectations(t)
}

func TestCreateOrganizationUseCase_ExistsByCodeError(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateOrganizationInput{
		Name:        "Test Organization",
		Code:        "TEST-ORG",
		Description: "Description about organization",
		Contact:     "test@organization.com",
	}

	dbError := ipamerrors.NewInternalError("failed to check organization code existence", nil)

	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 0).Return(false, dbError).Once()

	useCase := NewCreateOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}

func TestCreateOrganizationUseCase_CreateError(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := CreateOrganizationInput{
		Name:        "Test Organization",
		Code:        "TEST-ORG",
		Description: "Description about organization",
		Contact:     "test@organization.com",
	}

	dbError := ipamerrors.NewInternalError("failed to create organization", nil)

	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 0).Return(false, nil).Once()
	mockOrgRepo.EXPECT().Create(ctx, mock.MatchedBy(func(org *entity.Organization) bool {
		return org.Code == "TEST-ORG"
	})).Return(dbError).Once()

	useCase := NewCreateOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}

func TestCreateOrganizationUseCase_AuditInsertError(t *testing.T) {
	mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	auditErr := ipamerrors.NewInternalError("failed to insert audit event", nil)
	rec.Repo.FailInsert(auditErr)

	input := CreateOrganizationInput{
		Name:        "Test Organization",
		Code:        "TEST-ORG",
		Description: "Description about organization",
		Contact:     "test@organization.com",
	}

	mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 0).Return(false, nil).Once()
	mockOrgRepo.EXPECT().Create(ctx, mock.MatchedBy(func(org *entity.Organization) bool {
		return org.Code == "TEST-ORG"
	})).Return(nil).Once()

	useCase := NewCreateOrganizationUseCase(mockOrgRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.ErrorIs(t, err, auditErr)

	require.Equal(t, 1, rec.Tx.Calls())
	requireNoAuditEvent(t, rec)

	mockOrgRepo.AssertExpectations(t)
}

func TestCreateOrganizationUseCase_DuplicateCodeInAnotherCase(t *testing.T) {
	testCases := []string{"test-org", "Test-Org", "  TEST-org  "}
	for _, tc := range testCases {
		t.Run(tc, func(t *testing.T) {
			mockOrgRepo := mocks.NewOrganizationRepositoryMock(t)
			rec := audittest.New()
			ctx := context.Background()

			mockOrgRepo.EXPECT().ExistsByCode(ctx, "TEST-ORG", 0).Return(true, nil).Once()

			useCase := NewCreateOrganizationUseCase(mockOrgRepo, rec.Recorder)

			output, err := useCase.Execute(ctx, CreateOrganizationInput{
				Name:        "Test",
				Code:        tc,
				Description: "Description",
				Contact:     "contact@test.org",
			})

			require.Error(t, err)
			require.Nil(t, output)

			conflictErr := &ipamerrors.ConflictError{}
			require.ErrorAs(t, err, &conflictErr)
			require.Equal(t, "organization", conflictErr.Resource)

			requireNoAuditEvent(t, rec)

			mockOrgRepo.AssertExpectations(t)
		})
	}
}
