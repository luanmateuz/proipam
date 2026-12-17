package model

import "time"

type Admin struct {
	ID                int        `gorm:"type:integer;primaryKey;check:chk_admin_single_row,id=1"`
	PasswordHash      string     `gorm:"type:text;not null"`
	DefaultPassword   bool       `gorm:"type:boolean;not null"`
	SessionVersion    int        `gorm:"type:integer;not null"`
	APITokenID        *string    `gorm:"type:text"`
	APITokenCreatedAt *time.Time `gorm:"type:datetime"`
	SigningKey        []byte     `gorm:"type:blob;not null"`
	CreatedAt         time.Time  `gorm:"not null"`
	UpdatedAt         time.Time  `gorm:"not null"`
}

func (Admin) TableName() string {
	return "admin"
}
