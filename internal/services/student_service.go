package services

import "Fiber-backend/internal/models"

// Struct to contain student service
type StudentService struct{}

// Constructor function to create a new instance of StudentService
func NewStudentService() *StudentService {
	return &StudentService{}
}

// CalculateGrade is a method of StudentService
func (s *StudentService) CalculateGrade(req models.StudentScoreRequest) models.StudentReportResponse {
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

	// returns response
	return models.StudentReportResponse{
		StudentID:    req.StudentID,
		Name:         req.Name,
		AverageScore: avg,
		Grade:        grade,
		Status:       status,
	}
}
