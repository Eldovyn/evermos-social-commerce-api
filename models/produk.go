package models

import (
	"gorm.io/gorm"
)

type Produk struct {
	gorm.Model
	NamaProduk    string `gorm:"type:varchar(255)" json:"nama_produk"`
	Slug          string `gorm:"type:varchar(255)" json:"slug"`
	HargaReseller string `gorm:"type:varchar(255)" json:"harga_reseller"`
	HargaKonsumen string `gorm:"type:varchar(255)" json:"harga_konsumen"`
	Stok          int    `json:"stok"`
	Deskripsi     string `gorm:"type:text" json:"deskripsi"`
}
