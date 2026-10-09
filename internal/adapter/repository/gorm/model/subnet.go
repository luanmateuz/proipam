package model

import "time"

type Subnet struct {
	ID          int       `gorm:"primaryKey"`
	NetworkID   int       `gorm:"type:integer;not null;index:idx_subnet_network_id"`
	Name        string    `gorm:"type:text;not null;"`
	Network     string    `gorm:"type:text;not null;index:idx_subnet_network"`
	CIDR        int       `gorm:"type:integer;column:cidr;not null"`
	VlanID      *int      `gorm:"type:integer"` // optional vlan id
	Description string    `gorm:"type:text"`
	CreatedAt   time.Time `gorm:"not null"`
	UpdatedAt   time.Time `gorm:"not null"`

	// DB Relationships
	NetworkBlock Network `gorm:"foreignKey:NetworkID;references:ID"`
}

func (Subnet) TableName() string {
	return "subnets"
}
