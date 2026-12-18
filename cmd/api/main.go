package main

import (
	"Fiber-backend/internal/configs"
	"Fiber-backend/internal/controllers"
	"Fiber-backend/internal/middlewares"
	"Fiber-backend/internal/repositories"
	"Fiber-backend/internal/routes"
	"Fiber-backend/internal/services"

	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Printf("ERROR: No .env file found %v", err)
	}

	db := configs.InitDB()
	defer db.Close()

	// Initialize instance of Fibre app
	app := fiber.New(fiber.Config{
		AppName: "Student API",
	})

	// Dependency Injection Chain
	studentRepo := repositories.NewStudentRepository(db)                  // Initialise Repo by passing db
	studentService := services.NewStudentService(studentRepo)             // Pass the repo to the service constructor
	studentController := controllers.NewStudentController(studentService) // Pass the service to the controller constructor

	// Setting up logger
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${latency} ${method} ${path}\n",
	}))

	// Attaching global middlewares
	app.Use(middlewares.SetupCORS())
	app.Use(middlewares.SetupRateLimiter())

	// Create a global route group
	api := app.Group("/api/")

	// Register student routes under the "/api/" group
	routes.SetupStudentRoutes(api, studentController)

	// Start a server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Fatal(app.Listen(":" + port))
}
