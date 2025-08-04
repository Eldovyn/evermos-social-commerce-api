package routes

import (
	alamat "social-commerce-reseller-api/controllers"

	"social-commerce-reseller-api/middleware"

	"github.com/gofiber/fiber/v2"
)

func UserRoutes(app fiber.Router) {
	user := app.Group("/user", middleware.JwtMiddleware)

	user.Post("/alamat", alamat.AlamatController)
}
