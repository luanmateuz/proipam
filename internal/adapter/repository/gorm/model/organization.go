package model

import "time"

type Organization struct {
	ID          int       `gorm:"primaryKey"`
	Name        string    `gorm:"type:text;not null"`
	Code        string    `gorm:"type:text;size:10;not null;uniqueIndex:idx_organization_code"`
	Description string    `gorm:"type:text"`
	Contact     string    `gorm:"type:text"`
	Active      bool      `gorm:"type:boolean;default:true;index:idx_organization_active"`
	CreatedAt   time.Time `gorm:"not null"`
	UpdatedAt   time.Time `gorm:"not null"`

	// Relationships
	Networks []Network `gorm:"foreignKey:OrganizationID;constraint:OnDelete:RESTRICT"`
}

func (Organization) TableName() string {
	return "organizations"
}
