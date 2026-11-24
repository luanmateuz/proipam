package network

import (
	"context"
	stderr "errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestUpdateNetworkUseCase_Success(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	existingNetwork := &entity.Network{
		ID:             1,
		OrganizationID: 1,
		Network:        "172.10.0.0",
		CIDR:           16,
		Description:    "Old Description",
		Tags:           []string{"old-tag"},
		CreatedAt:      time.Now().Add(-48 * time.Hour),
		UpdatedAt:      time.Now().Add(-24 * time.Hour),
	}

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

	useCase := NewUpdateNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Network)

	require.Equal(t, 1, output.Network.ID)
	require.Equal(t, "Updated Description", output.Network.Description)
	require.Equal(t, []string{"new-tag-1", "new-tag-2"}, output.Network.Tags)

	require.Equal(t, existingNetwork.CreatedAt, output.Network.CreatedAt)
	// require.True(t, output.Network.UpdatedAt.After(existingNetwork.UpdatedAt))

	mockNetworkRepo.AssertExpectations(t)
}

func TestUpdateNetworkUseCase_NetworkNotFound(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	input := UpdateNetworkInput{
		ID:          999,
		Description: "Test Network",
		Tags:        []string{"test", "homelab"},
	}

	notFoundErr := errors.NewNotFoundError(999, "network")
	mockNetworkRepo.EXPECT().FindByID(ctx, 999).Return(nil, notFoundErr).Once()

	useCase := NewUpdateNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	notFound := &errors.NotFoundError{}
	ok := stderr.As(err, &notFound)
	require.True(t, ok)
	require.Equal(t, notFound, err)
	require.Equal(t, 999, notFound.ID)

	mockNetworkRepo.AssertExpectations(t)
}

func TestUpdateNetworkUseCase_FindByIDError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	input := UpdateNetworkInput{
		ID:          1,
		Description: "Updated",
		Tags:        []string{"tag"},
	}

	dbError := errors.NewInternalError("failed to update network block", nil)
	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(nil, dbError).Once()

	useCase := NewUpdateNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, dbError, err)

	mockNetworkRepo.AssertExpectations(t)
}

func TestUpdateNetworkUseCase_UpdateError(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	existingNetwork := &entity.Network{
		ID:             1,
		OrganizationID: 1,
		Network:        "10.0.0.0",
		CIDR:           8,
		Description:    "Old Description",
		Tags:           []string{"old-tag"},
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	input := UpdateNetworkInput{
		ID:          1,
		Description: "New Description",
		Tags:        []string{"new-tag"},
	}

	updateErr := errors.NewInternalError("failed to update network block", nil)

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(existingNetwork, nil)
	mockNetworkRepo.EXPECT().Update(ctx, mock.Anything).Return(updateErr).Once()

	useCase := NewUpdateNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, updateErr, err)

	mockNetworkRepo.AssertExpectations(t)
}

func TestUpdateNetworkUseCase_EmptyStringInTags(t *testing.T) {
	mockNetworkRepo := mocks.NewNetworkRepositoryMock(t)
	ctx := context.Background()

	existingNetwork := &entity.Network{
		ID:             1,
		OrganizationID: 1,
		Network:        "172.10.0.0",
		CIDR:           16,
		Description:    "Description",
		Tags:           []string{"old-tag"},
		CreatedAt:      time.Now().Add(-48 * time.Hour),
		UpdatedAt:      time.Now().Add(-24 * time.Hour),
	}

	input := UpdateNetworkInput{
		ID:          1,
		Description: "Updated Description",
		Tags:        []string{"tag1", "", "tag2", "   ", "tag3"},
	}

	mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(existingNetwork, nil).Once()
	mockNetworkRepo.EXPECT().Update(ctx, mock.AnythingOfType("*entity.Network")).Return(nil).Once()

	useCase := NewUpdateNetworkUseCase(mockNetworkRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	// Empty strings should be filtered out by domain logic
	require.Contains(t, output.Network.Tags, "tag1")
	require.Contains(t, output.Network.Tags, "tag2")
	require.Contains(t, output.Network.Tags, "tag3")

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
			ctx := context.Background()

			existingNetwork := &entity.Network{
				ID:             1,
				OrganizationID: 1,
				Network:        "172.10.0.0",
				CIDR:           16,
				Description:    "Old description",
				Tags:           []string{"old-tag"},
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
			}

			mockNetworkRepo.EXPECT().FindByID(ctx, 1).Return(existingNetwork, nil).Once()

			useCase := NewUpdateNetworkUseCase(mockNetworkRepo)

			output, err := useCase.Execute(ctx, tc.input)

			require.Error(t, err)
			require.Nil(t, output)
			require.Contains(t, err.Error(), tc.expectedErr)

			validationErr := &errors.ValidationError{}
			require.ErrorAs(t, err, &validationErr)

			mockNetworkRepo.AssertExpectations(t)
		})
	}
}
