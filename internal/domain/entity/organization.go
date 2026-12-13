package entity

import (
	"regexp"
	"strings"
	"time"

	"github.com/luanmateuz/proipam/pkg/errors"
)

const (
	MinOrganizationCodeLength = 3
	MaxOrganizationCodeLength = 10
)

var orgCodePattern = regexp.MustCompile(`^[A-Z0-9](?:[A-Z0-9-]*[A-Z0-9])?$`)

func NormalizeOrganizationCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

// Organization represents a top-level organizational unit that owns IP's network block.
type Organization struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Description string    `json:"description"`
	Contact     string    `json:"contact"` // Responsible
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// NewOrganization creates a new organization.
func NewOrganization(name, code, description, contact string) (*Organization, error) {
	org := &Organization{
		Name:        strings.TrimSpace(name),
		Code:        NormalizeOrganizationCode(code),
		Description: strings.TrimSpace(description),
		Contact:     strings.TrimSpace(contact),
		Active:      true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := org.Validate(); err != nil {
		return nil, err
	}

	return org, nil
}

// Update updates the organization.
func (o *Organization) Update(name, code, description, contact string) error {
	o.Name = strings.TrimSpace(name)
	o.Code = NormalizeOrganizationCode(code)
	o.Description = strings.TrimSpace(description)
	o.Contact = strings.TrimSpace(contact)
	o.UpdatedAt = time.Now()

	if err := o.Validate(); err != nil {
		return err
	}

	return nil
}

// Validate validates the organization.
func (o *Organization) Validate() error {
	if o.Name == "" {
		return errors.NewValidationError("name", "organization name is required")
	}
	if len(o.Name) < 2 {
		return errors.NewValidationError("name", "organization name must be at least 2 characters")
	}
	if len(o.Name) > 64 {
		return errors.NewValidationError("name", "organization name must not exceed 64 characters")
	}

	if o.Code == "" {
		return errors.NewValidationError("code", "organization code is required")
	}
	if len(o.Code) < MinOrganizationCodeLength || len(o.Code) > MaxOrganizationCodeLength {
		return errors.NewValidationError("code", "organization code must be 3-10 characters")
	}
	if !orgCodePattern.MatchString(o.Code) {
		return errors.NewValidationError("code",
			"organization code must contain only letters, numbers, and hyphens (no leading/trailing hyphens)")
	}

	if len(o.Description) > 256 {
		return errors.NewValidationError("description", "organization description must not exceed 256 characters")
	}

	if len(o.Contact) > 100 {
		return errors.NewValidationError("contact", "organization contact must not exceed 100 characters")
	}

	return nil
}

// IsActive returns true if the organization is active.
func (o *Organization) IsActive() bool {
	return o.Active
}

// Active marks the organization as active.
func (o *Organization) Activate() {
	o.Active = true
	o.UpdatedAt = time.Now()
}

// Dectivate marks the organization as inactive.
func (o *Organization) Dectivate() {
	o.Active = false
	o.UpdatedAt = time.Now()
}
