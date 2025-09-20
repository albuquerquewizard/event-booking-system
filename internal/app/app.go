package app

import (
	"event-booking-system/internal/config"
	"log"

	"github.com/gofiber/fiber/v2"
)

func StartApp() {
	cfg := config.LoadConfig()

	config.ConnectDB(cfg)

	app := fiber.New()

	app.Get("/ping", func(c *fiber.Ctx) error {
		return c.SendString("pong")
	})

	log.Println("Server running on 8080")
	err := app.Listen(":8080")
	if err != nil {
		log.Fatalf("failed to start server")
	}

}
