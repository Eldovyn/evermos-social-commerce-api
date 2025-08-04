package controllers

import (
	"regexp"
	"social-commerce-reseller-api/services"
	"social-commerce-reseller-api/utils"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type RegisterRequest struct {
	Name         string `json:"nama"`
	KataSandi    string `json:"kata_sandi"`
	NoTelp       string `json:"no_telp"`
	TanggalLahir string `json:"tanggal_lahir"`
	Pekerjaan    string `json:"pekerjaan"`
	Email        string `json:"email"`
	Provinsi     string `json:"provinsi"`
	Kota         string `json:"kota"`
}

func RegisterController(c *fiber.Ctx) error {
	var body RegisterRequest
	errors := make(map[string][]string)

	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid JSON body",
		})
	}

	province, err := utils.ValidateProvinceByName(body.Provinsi)
	if err != nil {
		errors["provinsi"] = append(errors["name"], "IS_INVALID")
	}

	regency, err := utils.FindRegencyByName(province.Id, body.Kota)
	if err != nil {
		errors["provinsi"] = append(errors["name"], "IS_INVALID")
	}

	if len(strings.TrimSpace(body.Name)) == 0 {
		errors["name"] = append(errors["name"], "IS_REQUIRED")
	} else {
		if len(body.Name) < 5 {
			errors["name"] = append(errors["name"], "TOO_SHORT")
		}
		if len(body.Name) > 255 {
			errors["name"] = append(errors["name"], "TOO_LONG")
		}
	}

	if len(strings.TrimSpace(body.Email)) == 0 {
		errors["email"] = append(errors["email"], "IS_REQUIRED")
	} else if !utils.IsValidEmail(body.Email) {
		errors["email"] = append(errors["email"], "INVALID_EMAIL")
	}

	var parsedDate time.Time
	if strings.TrimSpace(body.TanggalLahir) == "" {
		errors["tanggal_lahir"] = append(errors["tanggal_lahir"], "IS_REQUIRED")
	} else {
		var err error
		parsedDate, err = time.Parse("2006-01-02", body.TanggalLahir)
		if err != nil {
			errors["tanggal_lahir"] = append(errors["tanggal_lahir"], "IS_INVALID")
		}
	}

	if len(strings.TrimSpace(body.KataSandi)) == 0 {
		errors["kata_sandi"] = append(errors["kata_sandi"], "IS_REQUIRED")
	} else {
		if len(body.KataSandi) > 64 {
			errors["password_security"] = append(errors["password_security"], "TOO_LONG")
		}
		if len(body.KataSandi) < 8 {
			errors["password_security"] = append(errors["password_security"], "TOO_SHORT")
		}

		capitalRegex := regexp.MustCompile(`[A-Z]`)
		lowerRegex := regexp.MustCompile(`[a-z]`)
		numberRegex := regexp.MustCompile(`[0-9]`)
		symbolRegex := regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>/?]`)

		if !capitalRegex.MatchString(body.KataSandi) {
			errors["password_security"] = append(errors["password_security"], "NO_CAPITAL")
		}
		if !lowerRegex.MatchString(body.KataSandi) {
			errors["password_security"] = append(errors["password_security"], "NO_LOWERCASE")
		}
		if !numberRegex.MatchString(body.KataSandi) {
			errors["password_security"] = append(errors["password_security"], "NO_NUMBER")
		}
		if !symbolRegex.MatchString(body.KataSandi) {
			errors["password_security"] = append(errors["password_security"], "NO_SYMBOL")
		}
	}

	if len(errors) > 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"errors":  errors,
			"message": "invalid data",
		})
	}

	_, err = services.GetUserByEmail(body.Email)
	if err == nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"message": "email already exists",
		})
	}

	_, err = services.GetUserByNoTelp(body.NoTelp)
	if err == nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"message": "no telp already exists",
		})
	}

	hashedPassword, err := utils.HashPassword(body.KataSandi)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to hash password",
		})
	}

	user, err := services.CreateUser(body.Name, body.Email, hashedPassword, body.NoTelp, parsedDate, body.Pekerjaan, province.Id, regency.Id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "failed to create user",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "success register",
		"data":    user,
	})
}
