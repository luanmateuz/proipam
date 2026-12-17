package model

import "time"

type AllocationStatus string

const (
	StatusAssigned AllocationStatus = "assigned"
	StatusReserved AllocationStatus = "reserved"
)

type IP struct {
	ID         int              `gorm:"type:integer;primaryKey"`
	SubnetID   int              `gorm:"type:integer;not null;uniqueIndex:idx_ip_subnet_address,priority:1"`
	IPAddress  string           `gorm:"type:text;not null;uniqueIndex:idx_ip_subnet_address,priority:2;index:idx_ip_address"`
	MACAddress string           `gorm:"type:text"`
	Status     AllocationStatus `gorm:"type:text;not null;check:status IN ('assigned','reserved')"`
	Hostname   string           `gorm:"type:text;not null;index:idx_ip_hostname"`
	Note       string           `gorm:"type:text"`
	CreatedAt  time.Time        `gorm:"not null"`
	UpdatedAt  time.Time        `gorm:"not null"`

	Subnet Subnet `gorm:"foreignKey:SubnetID;references:ID"`
}

func (IP) TableName() string {
	return "ips"
}
