package models

import (
	"gorm.io/gorm"
)

type DetailTrx struct {
	gorm.Model
	Kuantitas  int `json:"kuantitas"`
	HargaTotal int `json:"harga_total"`
}
