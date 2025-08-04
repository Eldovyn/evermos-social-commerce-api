package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Nama         string `gorm:"type:varchar(255)"`
	KataSandi    string `gorm:"type:varchar(255)"`
	NoTelp       string `gorm:"type:varchar(255);unique"`
	TanggalLahir time.Time
	JenisKelamin string `gorm:"type:varchar(255)"`
	Tentang      string `gorm:"type:text"`
	Pekerjaan    string `gorm:"type:varchar(255)"`
	Email        string `gorm:"type:varchar(255);unique"`
	IdProvinsi   string `gorm:"type:varchar(255)"`
	IdKota       string `gorm:"type:varchar(255)"`
	IsAdmin      bool
	Alamat       []Alamat `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	Toko         Toko     `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}
