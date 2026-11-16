package model

import "time"

type AddressProbe struct {
	ID        int       `gorm:"type:integer;primaryKey"`
	SubnetID  int       `gorm:"type:integer;not null;uniqueIndex:idx_probe_subnet_address,priority:1"`
	IPAddress string    `gorm:"type:text;not null;uniqueIndex:idx_probe_subnet_address,priority:2"`
	Responded bool      `gorm:"type:boolean;not null;index:idx_probe_responded"`
	RTTNanos  int64     `gorm:"type:integer;not null;column:rtt_nanos"`
	ProbedAt  time.Time `gorm:"not null"`

	Subnet Subnet `gorm:"foreignKey:SubnetID;references:ID"`
}

func (AddressProbe) TableName() string {
	return "discovery_ips"
}
