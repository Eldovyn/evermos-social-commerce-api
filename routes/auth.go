package routes

import (
	register "social-commerce-reseller-api/controllers"

	"github.com/gofiber/fiber/v2"
)

func AuthRoutes(app fiber.Router) {
	auth := app.Group("/auth")

	auth.Post("/register", register.RegisterController)
	auth.Post("/login", register.LoginController)
}
