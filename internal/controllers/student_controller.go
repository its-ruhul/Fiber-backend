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

// HTTP handler method for POST Student Marks
func (sc *StudentController) ProcessStudentReport(c *fiber.Ctx) error {
	var req models.StudentScoreRequest

	//Parses the JSON request into req struct
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request payload",
		})
	}

	// Pass the request data to CalculateGrade
	report, err := sc.service.CalculateGrade(req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save student report",
		})
	}

	// Express response: 200 and render the result struct as JSON back to client.
	return c.Status(fiber.StatusOK).JSON(report)
}

// HTTP handler method for GET StudentReport
func (sc *StudentController) GetStudentReport(c *fiber.Ctx) error {

	studentID := c.Params("id")

	report, err := sc.service.GetStudentReport(studentID)

	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Student report not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(report)
}
