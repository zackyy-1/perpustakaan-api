package main

import (
	"github.com/gofiber/fiber/v2"
	"perpus-api/config"
	// "perpus-api/models"
	"perpus-api/routes"
)

func main() {
    app := fiber.New()
    config.ConnectDB()
	// config.DB.AutoMigrate(&models.Book{}, &models.User{})
	routes.Setup(app)

    // Route test
    app.Get("/", func(c *fiber.Ctx) error {
        return c.SendString("Fiber udah jalan nihh")
    })

    app.Listen(":3000")
}
