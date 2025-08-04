package controllers

import (
	"strings"

	"social-commerce-reseller-api/middleware"
	"social-commerce-reseller-api/services"

	seriliazers "social-commerce-reseller-api/serializers"
	"social-commerce-reseller-api/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type LoginRequest struct {
	NoTelp    string `json:"no_telp"`
	KataSandi string `json:"kata_sandi"`
}

func LoginController(c *fiber.Ctx) error {
	var body RegisterRequest
	errors := make(map[string][]string)

	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid JSON body",
		})
	}

	if len(strings.TrimSpace(body.KataSandi)) == 0 {
		errors["kata_sandi"] = append(errors["kata_sandi"], "IS_REQUIRED")
	}

	if len(strings.TrimSpace(body.NoTelp)) == 0 {
		errors["no_telp"] = append(errors["no_telp"], "IS_REQUIRED")
	}

	if len(errors) > 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"errors":  errors,
			"message": "invalid data",
		})
	}

	userData, err := services.GetUserByNoTelp(body.NoTelp)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "Invalid no_telp or kata_sandi",
		})
	}

	if !utils.CheckPasswordHash(body.KataSandi, userData.KataSandi) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "Invalid no_telp or kata_sandi",
		})
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id": userData.ID,
	})
	tokenString, _ := token.SignedString(middleware.JwtSecret)

	user := seriliazers.UserSerializer{
		ID:           int(userData.ID),
		CreatedAt:    userData.CreatedAt,
		UpdatedAt:    userData.UpdatedAt,
		DeleteAt:     userData.DeletedAt.Valid,
		Nama:         userData.Nama,
		NoTelp:       userData.NoTelp,
		TanggalLahir: userData.TanggalLahir,
		JenisKelamin: userData.JenisKelamin,
		Tentang:      userData.Tentang,
		Pekerjaan:    userData.Pekerjaan,
		Email:        userData.Email,
		IdProvinsi:   userData.IdProvinsi,
		IdKota:       userData.IdKota,
		IsAdmin:      userData.IsAdmin,
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "successfully login",
		"token":   tokenString,
		"data":    user,
	})

}
