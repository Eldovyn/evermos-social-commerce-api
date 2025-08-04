package models

import (
	"gorm.io/gorm"
)

type FotoProduk struct {
	gorm.Model
	Url string `gorm:"type:varchar(255)" json:"url"`
}
