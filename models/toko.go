package models

import (
	"gorm.io/gorm"
)

type Toko struct {
	gorm.Model
	NamaToko string `gorm:"type:varchar(255)" json:"nama_toko"`
	URLFoto  string `gorm:"type:varchar(255)" json:"url_foto"`
	UserID   uint   `gorm:"uniqueIndex"`
}
