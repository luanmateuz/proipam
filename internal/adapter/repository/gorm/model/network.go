package model

import "time"

type Network struct {
	ID             int       `gorm:"primaryKey"`
	OrganizationID int       `gorm:"not null"`
	Network        string    `gorm:"type:text;not null"`
	CIDR           int       `gorm:"not null"`
	Description    string    `gorm:"type:text"`
	Tags           string    `gorm:"type:text"`
	CreatedAt      time.Time `gorm:"not null"`
	UpdatedAt      time.Time `gorm:"not null"`

	// DB
	Organization Organization `gorm:"foreignKey:OrganizationID;references:ID"`
}

func (Network) TableName() string {
	return "networks"
}
