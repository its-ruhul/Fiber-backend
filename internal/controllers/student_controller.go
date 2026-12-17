// This controller bridges the gap between Fiber's HTTP context and the Service Layer

package controllers

import (
	"Fiber-backend/internal/models"
	"Fiber-backend/internal/services"

	"github.com/gofiber/fiber/v2"
)

// StudentController holds a pointer reference to StudentService
type StudentController struct {
	service *services.StudentService
}

// Constructor to inject StudentService into the controller
func NewStudentController(service *services.StudentService) *StudentController {
	return &StudentController{service: service}
}

// HTTP handler method.
func (sc *StudentController) ProcessStudentReport(c *fiber.Ctx) error {
	var req models.StudentScoreRequest

	//Parses the JSON request into req struct
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request payload",
		})
	}

	// Pass the request data to CalculateGrade
	report := sc.service.CalculateGrade(req)

	// Express response: 200 and render the result struct as JSON back to client.
	return c.Status(fiber.StatusOK).JSON(report)
}
