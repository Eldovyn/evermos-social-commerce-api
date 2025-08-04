package models

import (
	"gorm.io/gorm"
)

type Category struct {
	gorm.Model
	NamaCategory string `gorm:"type:varchar(255)" json:"nama_category"`
}
