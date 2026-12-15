package models

// StudentScoreRequest represnts the format of input data from the client
type StudentScoreRequest struct {
	StudentID string
	Name      string
	Scores    []float64
}

type StudentReportResponse struct {
	StudentID    string
	Name         string
	AverageScore float64
	Grade        string
	Status       string
}
