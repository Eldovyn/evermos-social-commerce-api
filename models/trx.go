package models

import (
	"gorm.io/gorm"
)

type Trx struct {
	gorm.Model
	HargaTotal  int    `json:"harga_total"`
	KodeInvoice string `gorm:"type:varchar(255)" json:"kode_invoice"`
	MethodBayar string `gorm:"type:varchar(255)" json:"method_bayar"`
}
