package main

import (
	"Fiber-backend/internal/controllers"
	"Fiber-backend/internal/routes"
	"Fiber-backend/internal/services"

	"log"

	"github.com/gofiber/fiber/v2"
)

func main() {

	// Initialize instance of Fibre app
	app := fiber.New(fiber.Config{
		AppName: "Student API",
	})

	// Instantiate the student Service using service constructor
	studentService := services.NewStudentService()

	// Pass the service to the controller constructor
	studentController := controllers.NewStudentController(studentService)

	// Create a global route group
	api := app.Group("/api/")

	// Register student routes under the "/api/" group
	routes.SetupStudentRoutes(api, studentController)

	// Start a server
	log.Fatal(app.Listen(":8080"))
}
