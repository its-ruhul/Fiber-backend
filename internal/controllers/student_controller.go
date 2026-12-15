package controllers

import (
	"Fiber-backend/internal/models"
	"Fiber-backend/internal/services"

	"github.com/gofiber/fiber/v2"
)

type StudentController struct {
	service *services.StudentService
}

func NewStudentController(service *services.StudentService) *StudentController {
	return &StudentController{service: service}
}

func (sc *StudentController) ProcessStudentReport(c *fiber.Ctx) error {
	var req models.StudentScoreRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request payload",
		})
	}

	report := sc.service.CalculateGrade(req)

	return c.Status(fiber.StatusOK).JSON(report)
}
