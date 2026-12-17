package models

// StudentScoreRequest represnts the format of input data from the client
type StudentScoreRequest struct {
	StudentID string    `json:"student_id"`
	Name      string    `json:"name"`
	Scores    []float64 `json:"scores"`
}

type StudentReportResponse struct {
	StudentID    string  `json:"student_id"`
	Name         string  `json:"name"`
	AverageScore float64 `json:"average_score"`
	Grade        string  `json:"grade"`
	Status       string  `json:"status"`
}
