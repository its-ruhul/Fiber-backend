package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
)

func main() {

	// Initialize instance of Fibre app
	app := fiber.New(fiber.Config{
		AppName: "Student API",
	})

	// Create a health route
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	// Start a server
	log.Fatal(app.Listen(":8080"))
}
