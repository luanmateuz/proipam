package subnet

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/mocks"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func TestUpdateSubnetUseCase_Success(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	vlan100 := 100
	vlan200 := 200

	existingSubnet := &entity.Subnet{
		ID:          1,
		NetworkID:   1,
		Name:        "Old Name",
		Network:     "10.0.1.0",
		CIDR:        24,
		VlanID:      &vlan100,
		Description: "Old description",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	input := UpdateSubnetInput{
		ID:          1,
		Name:        "Updated Name",
		Description: "Updated description",
		VlanID:      &vlan200,
	}

	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(existingSubnet, nil).Once()
	mockSubnetRepo.EXPECT().Update(ctx, mock.MatchedBy(func(s *entity.Subnet) bool {
		return s.ID == 1 &&
			s.Name == "Updated Name" &&
			s.Description == "Updated description" &&
			s.VlanID != nil &&
			*s.VlanID == 200
	})).Return(nil).Once()

	useCase := NewUpdateSubnetUseCase(mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Subnet)

	require.Equal(t, 1, output.Subnet.ID)
	require.Equal(t, "Updated Name", output.Subnet.Name)
	require.Equal(t, "Updated description", output.Subnet.Description)
	require.NotNil(t, output.Subnet.VlanID)
	require.Equal(t, 200, *output.Subnet.VlanID)

	// Network and CIDR should remain unchanged
	require.Equal(t, "10.0.1.0", output.Subnet.Network)
	require.Equal(t, 24, output.Subnet.CIDR)

	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateSubnetUseCase_Success_RemoveVLAN(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	vlan100 := 100

	existingSubnet := &entity.Subnet{
		ID:          1,
		NetworkID:   1,
		Name:        "Test Subnet",
		Network:     "10.0.1.0",
		CIDR:        24,
		VlanID:      &vlan100,
		Description: "Test",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	input := UpdateSubnetInput{
		ID:          1,
		Name:        "Test Subnet",
		Description: "Test",
		VlanID:      nil, // Remove VLAN
	}

	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(existingSubnet, nil).Once()
	mockSubnetRepo.EXPECT().Update(ctx, mock.MatchedBy(func(s *entity.Subnet) bool {
		return s.ID == 1 && s.VlanID == nil
	})).Return(nil).Once()

	useCase := NewUpdateSubnetUseCase(mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Subnet)

	require.Equal(t, 1, output.Subnet.ID)
	require.Nil(t, output.Subnet.VlanID)

	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateSubnetUseCase_Success_AddVLAN(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	vlan300 := 300

	existingSubnet := &entity.Subnet{
		ID:          1,
		NetworkID:   1,
		Name:        "Test Subnet",
		Network:     "10.0.1.0",
		CIDR:        24,
		VlanID:      nil,
		Description: "Test",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	input := UpdateSubnetInput{
		ID:          1,
		Name:        "Test Subnet",
		Description: "Test",
		VlanID:      &vlan300, // Add VLAN
	}

	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(existingSubnet, nil).Once()
	mockSubnetRepo.EXPECT().Update(ctx, mock.MatchedBy(func(s *entity.Subnet) bool {
		return s.ID == 1 && s.VlanID != nil && *s.VlanID == 300
	})).Return(nil).Once()

	useCase := NewUpdateSubnetUseCase(mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Subnet)

	require.Equal(t, 1, output.Subnet.ID)
	require.NotNil(t, output.Subnet.VlanID)
	require.Equal(t, 300, *output.Subnet.VlanID)

	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateSubnetUseCase_SubnetNotFound(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	input := UpdateSubnetInput{
		ID:          999,
		Name:        "Updated Name",
		Description: "Updated description",
		VlanID:      nil,
	}

	notFoundErr := errors.NewNotFoundError(999, "subnet not found")
	mockSubnetRepo.EXPECT().FindByID(ctx, 999).Return(nil, notFoundErr).Once()

	useCase := NewUpdateSubnetUseCase(mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, notFoundErr, err)

	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateSubnetUseCase_RepositoryUpdateError(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	vlan100 := 100

	existingSubnet := &entity.Subnet{
		ID:          1,
		NetworkID:   1,
		Name:        "Test Subnet",
		Network:     "10.0.1.0",
		CIDR:        24,
		VlanID:      &vlan100,
		Description: "Test",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	input := UpdateSubnetInput{
		ID:          1,
		Name:        "Updated Name",
		Description: "Updated description",
		VlanID:      &vlan100,
	}

	dbError := errors.NewInternalError("failed to update subnet", nil)

	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(existingSubnet, nil).Once()
	mockSubnetRepo.EXPECT().Update(ctx, mock.AnythingOfType("*entity.Subnet")).Return(dbError).Once()

	useCase := NewUpdateSubnetUseCase(mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.Error(t, err)
	require.Nil(t, output)

	require.Equal(t, dbError, err)

	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateSubnetUseCase_UpdateOnlyName(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	vlan100 := 100

	existingSubnet := &entity.Subnet{
		ID:          1,
		NetworkID:   1,
		Name:        "Old Name",
		Network:     "10.0.1.0",
		CIDR:        24,
		VlanID:      &vlan100,
		Description: "Same description",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	input := UpdateSubnetInput{
		ID:          1,
		Name:        "New Name",
		Description: "Same description",
		VlanID:      &vlan100,
	}

	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(existingSubnet, nil).Once()
	mockSubnetRepo.EXPECT().Update(ctx, mock.MatchedBy(func(s *entity.Subnet) bool {
		return s.ID == 1 && s.Name == "New Name"
	})).Return(nil).Once()

	useCase := NewUpdateSubnetUseCase(mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	require.Equal(t, "New Name", output.Subnet.Name)
	require.Equal(t, "Same description", output.Subnet.Description)

	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateSubnetUseCase_UpdateOnlyDescription(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	existingSubnet := &entity.Subnet{
		ID:          1,
		NetworkID:   1,
		Name:        "Same Name",
		Network:     "10.0.1.0",
		CIDR:        24,
		VlanID:      nil,
		Description: "Old description",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	input := UpdateSubnetInput{
		ID:          1,
		Name:        "Same Name",
		Description: "New description",
		VlanID:      nil,
	}

	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(existingSubnet, nil).Once()
	mockSubnetRepo.EXPECT().Update(ctx, mock.MatchedBy(func(s *entity.Subnet) bool {
		return s.ID == 1 && s.Description == "New description"
	})).Return(nil).Once()

	useCase := NewUpdateSubnetUseCase(mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	require.Equal(t, "Same Name", output.Subnet.Name)
	require.Equal(t, "New description", output.Subnet.Description)

	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateSubnetUseCase_TrimWhitespace(t *testing.T) {
	mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
	ctx := context.Background()

	existingSubnet := &entity.Subnet{
		ID:          1,
		NetworkID:   1,
		Name:        "Old Name",
		Network:     "10.0.1.0",
		CIDR:        24,
		VlanID:      nil,
		Description: "Old description",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	input := UpdateSubnetInput{
		ID:          1,
		Name:        "  Trimmed Name  ",
		Description: "  Trimmed Description  ",
		VlanID:      nil,
	}

	mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(existingSubnet, nil).Once()
	mockSubnetRepo.EXPECT().Update(ctx, mock.MatchedBy(func(s *entity.Subnet) bool {
		return s.ID == 1 &&
			s.Name == "Trimmed Name" &&
			s.Description == "Trimmed Description"
	})).Return(nil).Once()

	useCase := NewUpdateSubnetUseCase(mockSubnetRepo)

	output, err := useCase.Execute(ctx, input)

	require.NoError(t, err)
	require.NotNil(t, output)

	require.Equal(t, "Trimmed Name", output.Subnet.Name)
	require.Equal(t, "Trimmed Description", output.Subnet.Description)

	mockSubnetRepo.AssertExpectations(t)
}

func TestUpdateSubnetUseCase_InvalidInputIsNotPersisted(t *testing.T) {
	vlanTooHigh := 4095

	testCases := []struct {
		name        string
		input       UpdateSubnetInput
		expectedErr string
	}{
		{
			name:        "Empty name",
			input:       UpdateSubnetInput{ID: 1, Name: "", Description: "Test"},
			expectedErr: "name is required",
		},
		{
			name:        "Name too long",
			input:       UpdateSubnetInput{ID: 1, Name: strings.Repeat("n", 65), Description: "Test"},
			expectedErr: "must not exceed 64 characters",
		},
		{
			name:        "Description too long",
			input:       UpdateSubnetInput{ID: 1, Name: "Valid Name", Description: strings.Repeat("d", 257)},
			expectedErr: "description must not exceed 256 characters",
		},
		{
			name:        "Vlan out of range",
			input:       UpdateSubnetInput{ID: 1, Name: "Valid Name", Description: "Test", VlanID: &vlanTooHigh},
			expectedErr: "vlanid must be between 1 and 4094",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockSubnetRepo := mocks.NewSubnetRepositoryMock(t)
			ctx := context.Background()

			vlan100 := 100
			existingSubnet := &entity.Subnet{
				ID:          1,
				NetworkID:   1,
				Name:        "Old Name",
				Network:     "10.0.1.0",
				CIDR:        24,
				VlanID:      &vlan100,
				Description: "Old description",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			}

			mockSubnetRepo.EXPECT().FindByID(ctx, 1).Return(existingSubnet, nil).Once()

			useCase := NewUpdateSubnetUseCase(mockSubnetRepo)

			output, err := useCase.Execute(ctx, tc.input)

			require.Error(t, err)
			require.Nil(t, output)
			require.Contains(t, err.Error(), tc.expectedErr)

			validationErr := &errors.ValidationError{}
			require.ErrorAs(t, err, &validationErr)

			mockSubnetRepo.AssertExpectations(t)
		})
	}
}
