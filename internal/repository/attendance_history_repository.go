package repository

import (
	"database/sql"
	"time"

	"github.com/Alvi19/backend-golang-test/internal/domain"
)

type AttendanceHistoryRepository interface {
	Create(h *domain.AttendanceHistory) error
	GetAll() ([]domain.AttendanceHistory, error)
	GetByAttendanceID(attendanceID string) ([]domain.AttendanceHistory, error)
}

type attendanceHistoryRepository struct {
	db *sql.DB
}

func NewAttendanceHistoryRepository(db *sql.DB) AttendanceHistoryRepository {
	return &attendanceHistoryRepository{db}
}

func (r *attendanceHistoryRepository) Create(h *domain.AttendanceHistory) error {
	query := `
		INSERT INTO attendance_history (employee_id, attendance_id, date_attendance, attendance_type, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		RETURNING id
	`
	return r.db.QueryRow(query, h.EmployeeID, h.AttendanceID, time.Now(), h.AttendanceType, h.Description).Scan(&h.ID)
}

func (r *attendanceHistoryRepository) GetAll() ([]domain.AttendanceHistory, error) {
	rows, err := r.db.Query(`
		SELECT 
			id,
			employee_id,
			attendance_id,
			date_attendance,
			attendance_type,
			description,
			created_at,
			updated_at
		FROM attendance_history
		ORDER BY date_attendance DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var histories []domain.AttendanceHistory
	for rows.Next() {
		var h domain.AttendanceHistory
		if err := rows.Scan(
			&h.ID,
			&h.EmployeeID,
			&h.AttendanceID,
			&h.DateAttendance,
			&h.AttendanceType,
			&h.Description,
			&h.CreatedAt,
			&h.UpdatedAt,
		); err != nil {
			return nil, err
		}
		histories = append(histories, h)
	}
	return histories, nil
}

func (r *attendanceHistoryRepository) GetByAttendanceID(attendanceID string) ([]domain.AttendanceHistory, error) {
	rows, err := r.db.Query(`
		SELECT 
			id,
			employee_id,
			attendance_id,
			date_attendance,
			attendance_type,
			description,
			created_at,
			updated_at
		FROM attendance_history
		WHERE attendance_id = $1
		ORDER BY date_attendance ASC
	`, attendanceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var histories []domain.AttendanceHistory
	for rows.Next() {
		var h domain.AttendanceHistory
		if err := rows.Scan(
			&h.ID,
			&h.EmployeeID,
			&h.AttendanceID,
			&h.DateAttendance,
			&h.AttendanceType,
			&h.Description,
			&h.CreatedAt,
			&h.UpdatedAt,
		); err != nil {
			return nil, err
		}
		histories = append(histories, h)
	}
	return histories, nil
}
