package services

import (
	"social-commerce-reseller-api/database"
	"social-commerce-reseller-api/models"
	"time"
)

func CreateUser(nama, email, password, noTelp string, tanggalLahir time.Time, pekerjaan, idProvinsi, idKota string) (*models.User, error) {
	user := models.User{
		Nama:         nama,
		Email:        email,
		KataSandi:    password,
		NoTelp:       noTelp,
		TanggalLahir: tanggalLahir,
		Pekerjaan:    pekerjaan,
		IdProvinsi:   idProvinsi,
		IdKota:       idKota,
		Toko: models.Toko{
			NamaToko: nama + "'s Toko",
		},
	}

	if err := database.DB.Create(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUserByEmail(email string) (*models.User, error) {
	var user models.User

	if err := database.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func GetUserByNoTelp(noTelp string) (*models.User, error) {
	var user models.User

	if err := database.DB.Where("no_telp = ?", noTelp).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func UserLogin(noTelp, password string) (*models.User, error) {
	var user models.User

	if err := database.DB.Where("no_telp = ? AND kata_sandi = ?", noTelp, password).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}
