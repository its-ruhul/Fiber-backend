package routes

import (
	"Fiber-backend/internal/controllers"

	"github.com/gofiber/fiber/v2"
)

func SetupStudentRoutes(router fiber.Router, studentController *controllers.StudentController) {

	// Create a sub-group scoped to "/students"
	studentGroup := router.Group("/students")

	// Register a POST endpoint at "/students/grade"
	studentGroup.Post("/grade", studentController.ProcessStudentReport)

	// Register a GET endpoint at "/students/:id"
	studentGroup.Get("/:id", studentController.GetStudentReport)
}
