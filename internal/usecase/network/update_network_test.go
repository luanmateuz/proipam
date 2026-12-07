package network

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/internal/usecase/audit/audittest"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestUpdateNetworkUseCase_Success(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	existingNetwork := newExistingNetwork()
	createdAt := existingNetwork.CreatedAt

	input := UpdateNetworkInput{
		ID:          1,
		Description: "Updated Description",
		Tags:        []string{"new-tag-1", "new-tag-2"},
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(existingNetwork, nil).Once()
	mockNetworkRepo.EXPECT().Update(ctx, mock.MatchedBy(func(n *entity.Network) bool {
		return n.ID == 1 &&
			n.Description == "Updated Description" &&
			len(n.Tags) == 2 &&
			n.Tags[0] == "new-tag-1" &&
			n.Tags[1] == "new-tag-2"
	})).Return(nil).Once()

	useCase := NewUpdateNetworkUseCase(mockNetworkRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Network)

	require.Equal(t, 1, output.Network.ID)
	require.Equal(t, "Updated Description", output.Network.Description)
	require.Equal(t, []string{"new-tag-1", "new-tag-2"}, output.Network.Tags)
	require.Equal(t, createdAt, output.Network.CreatedAt)

	require.Equal(t, 1, rec.Tx.Calls())

	event := requireSingleAuditEvent(t, rec, entity.AuditUpdate, 1)

	before := decodeNetworkSnapshot(t, event.Before)
	require.Equal(t, "Old Description", before.Description)
	require.Equal(t, []string{"old-tag"}, before.Tags)

	after := decodeNetworkSnapshot(t, event.After)
	require.Equal(t, "Updated Description", after.Description)
	require.Equal(t, []string{"new-tag-1", "new-tag-2"}, after.Tags)

	mockNetworkRepo.AssertExpectations(t)
}

func TestUpdateNetworkUseCase_NetworkNotFound(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := UpdateNetworkInput{
		ID:          999,
		Description: "Test Network",
		Tags:        []string{"test", "homelab"},
	}

	notFoundErr := errors.NewNotFoundError(999, "network")
	mockNetworkRepo.EXPECT().FindByID(ctx, 999).Return(nil, notFoundErr).Once()

	useCase := NewUpdateNetworkUseCase(mockNetworkRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	notFound := &errors.NotFoundError{}
	require.ErrorAs(t, err, &notFound)
	require.Equal(t, notFoundErr, notFound)
	require.Equal(t, 999, notFound.ID)

	requireNoAuditEvent(t, rec)

	mockNetworkRepo.AssertExpectations(t)
}

func TestUpdateNetworkUseCase_FindByIDError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := UpdateNetworkInput{
		ID:          1,
		Description: "Updated",
		Tags:        []string{"tag"},
	}

	dbError := errors.NewInternalError("failed to find network block", nil)
	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(nil, dbError).Once()

	useCase := NewUpdateNetworkUseCase(mockNetworkRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, dbError, err)

	requireNoAuditEvent(t, rec)

	mockNetworkRepo.AssertExpectations(t)
}

func TestUpdateNetworkUseCase_UpdateError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := UpdateNetworkInput{
		ID:          1,
		Description: "New Description",
		Tags:        []string{"new-tag"},
	}

	updateErr := errors.NewInternalError("failed to update network block", nil)

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newExistingNetwork(), nil).Once()
	mockNetworkRepo.EXPECT().Update(ctx, mock.MatchedBy(func(n *entity.Network) bool {
		return n.ID == 1 && n.Description == "New Description"
	})).Return(updateErr).Once()

	useCase := NewUpdateNetworkUseCase(mockNetworkRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.Equal(t, updateErr, err)

	requireNoAuditEvent(t, rec)

	mockNetworkRepo.AssertExpectations(t)
}

func TestUpdateNetworkUseCase_EmptyStringInTags(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	input := UpdateNetworkInput{
		ID:          1,
		Description: "Updated Description",
		Tags:        []string{"tag1", "", "tag2", "   ", " tag3 "},
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newExistingNetwork(), nil).Once()
	mockNetworkRepo.EXPECT().Update(ctx, mock.MatchedBy(func(n *entity.Network) bool {
		return n.ID == 1 && len(n.Tags) == 3
	})).Return(nil).Once()

	useCase := NewUpdateNetworkUseCase(mockNetworkRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	// Empty strings are filtered out and the remaining tags are trimmed by the domain.
	require.Equal(t, []string{"tag1", "tag2", "tag3"}, output.Network.Tags)

	event := requireSingleAuditEvent(t, rec, entity.AuditUpdate, 1)
	require.Equal(t, []string{"tag1", "tag2", "tag3"}, decodeNetworkSnapshot(t, event.After).Tags)

	mockNetworkRepo.AssertExpectations(t)
}

func TestUpdateNetworkUseCase_InvalidInputIsNotPersisted(t *testing.T) {
	testCases := []struct {
		name        string
		input       UpdateNetworkInput
		expectedErr string
	}{
		{
			name:        "Description too long",
			input:       UpdateNetworkInput{ID: 1, Description: strings.Repeat("d", 257), Tags: []string{"tag"}},
			expectedErr: "description must not exceed 256 characters",
		},
		{
			name:        "Too many tags",
			input:       UpdateNetworkInput{ID: 1, Tags: []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11"}},
			expectedErr: "must not have more than 10 tags",
		},
		{
			name:        "Tag too long",
			input:       UpdateNetworkInput{ID: 1, Tags: []string{strings.Repeat("t", 33)}},
			expectedErr: "tag must not exceed 32 characters",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
			rec := audittest.New()
			ctx := context.Background()

			mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newExistingNetwork(), nil).Once()

			useCase := NewUpdateNetworkUseCase(mockNetworkRepo, rec.Recorder)

			output, err := useCase.Execute(ctx, tc.input)

			require.Error(t, err)
			require.Nil(t, output)
			require.Contains(t, err.Error(), tc.expectedErr)

			validationErr := &errors.ValidationError{}
			require.ErrorAs(t, err, &validationErr)

			requireNoAuditEvent(t, rec)

			mockNetworkRepo.AssertExpectations(t)
		})
	}
}

func TestUpdateNetworkUseCase_AuditInsertError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	rec := audittest.New()
	ctx := context.Background()

	auditErr := errors.NewInternalError("failed to insert audit event", nil)
	rec.Repo.FailInsert(auditErr)

	input := UpdateNetworkInput{
		ID:          1,
		Description: "Updated Description",
		Tags:        []string{"tag"},
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(newExistingNetwork(), nil).Once()
	mockNetworkRepo.EXPECT().Update(ctx, mock.MatchedBy(func(n *entity.Network) bool {
		return n.ID == 1 && n.Description == "Updated Description"
	})).Return(nil).Once()

	useCase := NewUpdateNetworkUseCase(mockNetworkRepo, rec.Recorder)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)
	require.ErrorIs(t, err, auditErr)

	require.Equal(t, 1, rec.Tx.Calls())
	requireNoAuditEvent(t, rec)

	mockNetworkRepo.AssertExpectations(t)
}
