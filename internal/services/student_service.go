package services

import (
	"Fiber-backend/internal/models"
	"Fiber-backend/internal/repositories"
)

// Struct to contain student service
type StudentService struct {
	repo *repositories.StudentRepository
}

// Constructor function to create a new instance of StudentService
func NewStudentService(repo *repositories.StudentRepository) *StudentService {
	return &StudentService{repo: repo}
}

// CalculateGrade is a method of StudentService
func (s *StudentService) CalculateGrade(req models.StudentScoreRequest) (*models.StudentReportResponse, error) {
	var total float64

	// Iterates through the elements in array to calculate total
	for _, score := range req.Scores {
		total += score
	}

	avg := 0.0
	if len(req.Scores) > 0 {
		avg = total / float64(len(req.Scores))
	}

	grade := "F"
	status := "FAIL"
	if avg >= 90 {
		grade = "A"
		status = "PASS"
	} else if avg >= 75 {
		grade = "B"
		status = "PASS"
	} else if avg >= 50 {
		grade = "C"
		status = "PASS"
	}

	report := models.StudentReportResponse{
		StudentID:    req.StudentID,
		Name:         req.Name,
		AverageScore: avg,
		Grade:        grade,
		Status:       status,
	}

	// Save to DataBase
	err := s.repo.SaveReport(report)

	if err != nil {
		return nil, err
	}

	// returns response
	return &report, nil
}

// Read fro the database using studentID
func (s *StudentService) GetStudentReport(studentID string) (*models.StudentReportResponse, error) {
	return s.repo.GetReportById(studentID)
}
