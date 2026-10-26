package entity

import (
	"testing"

	ipamerrors "github.com/luanmateuz/proipam/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOrganization_NewOrganization(t *testing.T) {
	var tests = []struct {
		scenario    string
		name        string
		code        string
		description string
		contact     string
		wantErr     bool
		fieldErr    string
	}{
		{
			"New valid organization",
			"Test Organization",
			"TEST-ORG",
			"",
			"",
			false,
			"",
		},
		{
			"New valid organization with description",
			"Test Organization",
			"TEST-ORG",
			"Simple description about organization",
			"",
			false,
			"",
		},
		{
			"New valid organization with description and contact",
			"Test Organization",
			"TEST-ORG",
			"Simple description about organization",
			"contact@test.com",
			false,
			"",
		},
		{
			"New invalid organization without Name",
			"",
			"TEST-ORG",
			"Simple description about organization",
			"contact@test.com",
			true,
			"name",
		},
		{
			"New invalid organization without Code",
			"Test Organization",
			"",
			"Simple description about organization",
			"contact@test.com",
			true,
			"code",
		},
	}

	for _, tt := range tests {
		t.Run(tt.scenario, func(t *testing.T) {
			org, err := NewOrganization(
				tt.name,
				tt.code,
				tt.description,
				tt.contact,
			)

			if tt.wantErr {
				require.Error(t, err)
				require.Nil(t, org)

				var validationErr *ipamerrors.ValidationError

				require.ErrorAs(t, err, &validationErr, "expected a ValidationError")

				if tt.fieldErr != "" {
					assert.Equal(t, tt.fieldErr, validationErr.Field)
				}
				return
			}

			require.NoError(t, err)
			require.NotNil(t, org)

			assert.Equal(t, tt.name, org.Name)
			assert.Equal(t, tt.code, org.Code)
			assert.Equal(t, tt.description, org.Description)
			assert.True(t, org.Active)
		})
	}

}

func TestOrganization_UpdateOrganization(t *testing.T) {
	org, err := NewOrganization("Initial Name", "INIT", "Initial Desc", "Initial Contact")
	require.NoError(t, err)
	require.NotNil(t, org)

	var tests = []struct {
		scenario    string
		name        string
		code        string
		description string
		contact     string
		wantErr     bool
		fieldErr    string
	}{
		{
			"Update with valid data and trim spaces",
			"  Updated Name  ",
			" upd  ", // "UPD"
			"Updated Description",
			"updated@test.com",
			false,
			"",
		},
		{
			"Fail update due to empty name",
			"",
			"UPD",
			"Updated Description",
			"updated@test.com",
			true,
			"name",
		},
		{
			"Fail update due to long code",
			"Updated Name",
			"TESTTOOLONGCODE",
			"Updated Description",
			"updated@test.com",
			true,
			"code",
		},
	}

	for _, tt := range tests {
		t.Run(tt.scenario, func(t *testing.T) {
			err := org.Update(tt.name, tt.code, tt.description, tt.contact)

			if tt.wantErr {
				require.Error(t, err)
				var validationErr *ipamerrors.ValidationError
				require.ErrorAs(t, err, &validationErr, "expected a ValidationError")
				assert.Equal(t, tt.fieldErr, validationErr.Field)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, "Updated Name", org.Name)
			assert.Equal(t, "UPD", org.Code)
			assert.Equal(t, tt.description, org.Description)
			assert.Equal(t, tt.contact, org.Contact)
		})
	}
}

func TestOrganizaTion_ValidateCode(t *testing.T) {
	var tests = []struct {
		name     string
		code     string
		expected string
		wantErr  bool
		fieldErr string
	}{
		{
			"Lowercase",
			"test-org",
			"TEST-ORG",
			false,
			"",
		},
		{
			"Uppercase",
			"TEST-ORG",
			"TEST-ORG",
			false,
			"",
		},
		{
			"Spaces",
			"      TEST-ORG      ",
			"TEST-ORG",
			false,
			"",
		},
		{
			"Space and hypens",
			"      TEST-ORG",
			"TEST-ORG",
			false,
			"",
		},
		{
			"Space between",
			"TEST ORG",
			"TEST-ORG",
			true,
			"code",
		},
		{
			"Start with hypens",
			"----TEST-ORG",
			"TEST-ORG",
			true,
			"code",
		},
		{
			"Special chars",
			"TEST@ORG",
			"TEST-ORG",
			true,
			"code",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			org, err := NewOrganization(
				"Test Organization",
				tt.code,
				"",
				"",
			)

			if tt.wantErr {
				assert.Error(t, err, "expected a error for code '%s'", tt.code)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, org)

			assert.Equal(t, tt.expected, org.Code)
		})
	}
}

func TestOrganization_ValidateBoundaries(t *testing.T) {
	var tests = []struct {
		scenario string
		org      Organization
		fieldErr string
	}{
		{
			"Name too short",
			Organization{Name: "T", Code: "TEST"},
			"name",
		},
		{
			"Name too long",
			Organization{Name: string(make([]byte, 65)), Code: "TEST"},
			"name",
		},
		{
			"Code too short",
			Organization{Name: "Test Organization", Code: "T"},
			"code",
		},
		{
			"Code too long",
			Organization{Name: "Test Organization", Code: "TESTTOOLONGCODE"},
			"code",
		},
		{
			"Description too long",
			Organization{Name: "Test Organization", Code: "TEST", Description: string(make([]byte, 257))},
			"description",
		},
		{
			"Contact too long",
			Organization{Name: "Test Organization", Code: "TEST", Contact: string(make([]byte, 101))},
			"contact",
		},
	}

	for _, tt := range tests {
		t.Run(tt.scenario, func(t *testing.T) {
			err := tt.org.Validate()
			require.Error(t, err)

			var validationErr *ipamerrors.ValidationError
			require.ErrorAs(t, err, &validationErr, "expected a ValidationError")
			assert.Equal(t, tt.fieldErr, validationErr.Field)
		})
	}
}

func TestOrganization_StatusToggles(t *testing.T) {
	org, err := NewOrganization("Test Status", "STATUS", "", "")
	require.NoError(t, err)

	assert.True(t, org.IsActive())
	initialUpdateAt := org.UpdatedAt

	org.Dectivate()
	assert.False(t, org.IsActive())
	assert.True(t, org.UpdatedAt.After(initialUpdateAt) || org.UpdatedAt.Equal(initialUpdateAt))

	deactivatedUpdateAt := org.UpdatedAt

	org.Activate()
	assert.True(t, org.IsActive())
	assert.True(t, org.UpdatedAt.After(deactivatedUpdateAt) || org.UpdatedAt.Equal(deactivatedUpdateAt))
}
