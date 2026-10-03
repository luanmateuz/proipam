package domain

import (
	"errors"
	"strings"
	"time"
)

// Organization represents a top-level organizational unit that owns IP's network block
type Organization struct {
	ID          int
	Name        string
	Code        string
	Description string
	Contact     string // Responsible
	Active      bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewOrganization creates a new organization
func NewOrganization(name, code, description, contact string) (*Organization, error) {
	org := &Organization{
		Name:        strings.TrimSpace(name),
		Code:        strings.TrimSpace(code),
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

// Update updates the organization
func (o *Organization) Update(name, code, description, contact string) error {
	o.Name = strings.TrimSpace(name)
	o.Code = strings.TrimSpace(code)
	o.Description = strings.TrimSpace(description)
	o.Contact = strings.TrimSpace(contact)
	o.UpdatedAt = time.Now()

	if err := o.Validate(); err != nil {
		return err
	}

	return nil
}

func (o *Organization) Validate() error {
	if o.Name == "" {
		return errors.New("organization name is empty")
	}
	if len(o.Name) < 2 {
		return errors.New("organization name must be at least 2 characters")
	}
	if len(o.Name) > 64 {
		return errors.New("organization name must not exceed 64 characters")
	}

	if o.Code != "" && len(o.Code) < 3 {
		return errors.New("organization code must be at least 3 characters")
	}
	if o.Code != "" && len(o.Code) > 10 {
		return errors.New("organization code must not exceed 10 characters")
	}

	if len(o.Description) > 256 {
		return errors.New("organization description must not exceed 256 characters")
	}

	if len(o.Contact) > 100 {
		return errors.New("organization contact must not exceed 100 characters")
	}

	return nil
}

// IsActive returns true if the organization is active
func (o *Organization) IsActive() bool {
	return o.Active
}

func (o *Organization) Activate() {
	o.Active = true
	o.UpdatedAt = time.Now()
}

func (o *Organization) Dectivate() {
	o.Active = false
	o.UpdatedAt = time.Now()
}
