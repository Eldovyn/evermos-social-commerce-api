package models

import (
	"gorm.io/gorm"
)

type Alamat struct {
	gorm.Model
	JudulAlamat  string `gorm:"type:varchar(255); not null"`
	NamaPenerima string `gorm:"type:varchar(255); not null"`
	NoTelp       string `gorm:"type:varchar(255); not null"`
	DetailAlamat string `gorm:"type:varchar(255); not null"`
	UserID       uint   `gorm:"not null"`
}
