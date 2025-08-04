package controllers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type PostAlamatRequest struct {
	JudulAlamat  string `json:"judul_alamat"`
	NamaPenerima string `json:"nama_penerima"`
	NoTelp       string `json:"no_telp"`
	Provinsi     string `json:"detail_alamat"`
}

func AlamatController(c *fiber.Ctx) error {
	user := c.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)

	id := int(claims["id"].(float64))
	idStr := strconv.Itoa(id)

	var body PostAlamatRequest
	errors := make(map[string][]string)

	if len(strings.TrimSpace(body.JudulAlamat)) == 0 {
		errors["kata_sandi"] = append(errors["kata_sandi"], "IS_REQUIRED")
	} else {

	}

	if len(strings.TrimSpace(body.NamaPenerima)) == 0 {
		errors["no_telp"] = append(errors["no_telp"], "IS_REQUIRED")
	}

	if len(strings.TrimSpace(body.NoTelp)) == 0 {
		errors["no_telp"] = append(errors["no_telp"], "IS_REQUIRED")
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid JSON body",
		})
	}

	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
		"error": "Invalid JSON body, ID: " + idStr,
	})
}
