package main

import (
	database "social-commerce-reseller-api/database"
	"social-commerce-reseller-api/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {
	database.Connect()

	app := fiber.New()

	routes.AuthRoutes(app)
	routes.UserRoutes(app)

	app.Listen(":3000")
}
