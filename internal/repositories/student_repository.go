package repositories

import (
	"Fiber-backend/internal/models"
	"database/sql"
)

type StudentRepository struct {
	db *sql.DB
}

func NewStudentRepository(db *sql.DB) *StudentRepository {
	return &StudentRepository{db: db}
}

// Inserts or updates a student report.
func (r *StudentRepository) SaveReport(report models.StudentReportResponse) error {
	query := `
		INSERT INTO student_reports (student_id, name, average_score, grade, status)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (student_id) DO UPDATE
			SET name = EXCLUDED.name, average_score = EXCLUDED.average_score,
				grade = EXCLUDED.grade, status = EXCLUDED.status; 
	`
	_, err := r.db.Exec(query, report.StudentID, report.Name, report.AverageScore, report.Grade, report.Status)
	return err
}

// Fetches report id from the database
func (r *StudentRepository) GetReportById(studentID string) (*models.StudentReportResponse, error) {
	query := `
		SELECT student_id, name, average_score, grade, status
		FROM student_reports
		WHERE student_id = $1;
	`

	var report models.StudentReportResponse
	err := r.db.QueryRow(query, studentID).Scan(
		&report.StudentID,
		&report.Name,
		&report.AverageScore,
		&report.Grade,
		&report.Status,
	)

	if err != nil {
		return nil, err
	}
	return &report, nil
}
