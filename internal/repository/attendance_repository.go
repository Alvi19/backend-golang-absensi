package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/Alvi19/backend-golang-test/internal/domain"
)

type AttendanceRepository interface {
	CreateClockIn(a *domain.Attendance) error
	UpdateClockOut(a *domain.Attendance) error
	GetAll() ([]domain.Attendance, error)
	GetByID(attendanceID string) (*domain.Attendance, error)
}

type attendanceRepository struct {
	db *sql.DB
}

func NewAttendanceRepository(db *sql.DB) AttendanceRepository {
	return &attendanceRepository{db}
}

func (r *attendanceRepository) CreateClockIn(a *domain.Attendance) error {
	query := `
		INSERT INTO attendance (employee_id, attendance_id, clock_in, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRow(query, a.EmployeeID, a.AttendanceID, time.Now()).
		Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
}

func (r *attendanceRepository) UpdateClockOut(a *domain.Attendance) error {
	query := `
		UPDATE attendance
		SET clock_out = $1, updated_at = NOW()
		WHERE LOWER(attendance_id) = LOWER($2)
		RETURNING id, clock_in, clock_out, updated_at
	`

	err := r.db.QueryRow(query, time.Now(), a.AttendanceID).
		Scan(&a.ID, &a.ClockIn, &a.ClockOut, &a.UpdatedAt)
	if err == sql.ErrNoRows {
		return fmt.Errorf("attendance not found")
	}
	if err != nil {
		return err
	}
	return nil
}

func (r *attendanceRepository) GetAll() ([]domain.Attendance, error) {
	rows, err := r.db.Query(`
		SELECT id, employee_id, attendance_id, clock_in, clock_out, created_at, updated_at
		FROM attendance ORDER BY id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var attendances []domain.Attendance
	for rows.Next() {
		var a domain.Attendance
		if err := rows.Scan(
			&a.ID, &a.EmployeeID, &a.AttendanceID,
			&a.ClockIn, &a.ClockOut, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, err
		}
		attendances = append(attendances, a)
	}
	return attendances, nil
}

func (r *attendanceRepository) GetByID(attendanceID string) (*domain.Attendance, error) {
	var a domain.Attendance
	err := r.db.QueryRow(`
		SELECT id, employee_id, attendance_id, clock_in, clock_out, created_at, updated_at
		FROM attendance WHERE attendance_id = $1
	`, attendanceID).Scan(
		&a.ID, &a.EmployeeID, &a.AttendanceID,
		&a.ClockIn, &a.ClockOut, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}
