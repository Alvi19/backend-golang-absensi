package repository

import (
	"database/sql"
	"time"

	"github.com/Alvi19/backend-golang-test/internal/domain"
)

type AttendanceLogRepository interface {
	GetAttendanceLogs(date string, departementID int) ([]domain.AttendanceLog, error)
}

type attendanceLogRepository struct {
	db *sql.DB
}

func NewAttendanceLogRepository(db *sql.DB) AttendanceLogRepository {
	return &attendanceLogRepository{db}
}

func (r *attendanceLogRepository) GetAttendanceLogs(date string, departementID int) ([]domain.AttendanceLog, error) {
	query := `
		SELECT 
			e.employee_id,
			e.name AS employee_name,
			d.departement_name,
			d.max_clock_in_time,
			d.max_clock_out_time,
			a.clock_in,
			a.clock_out,
			a.created_at
		FROM attendance a
		JOIN employee e ON e.employee_id = a.employee_id
		JOIN departement d ON d.id = e.departement_id
		WHERE DATE(a.created_at) = $1
	`

	args := []interface{}{date}
	if departementID != 0 {
		query += " AND e.departement_id = $2"
		args = append(args, departementID)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []domain.AttendanceLog
	for rows.Next() {
		var log domain.AttendanceLog
		var clockIn, clockOut sql.NullTime
		var maxIn, maxOut sql.NullTime

		if err := rows.Scan(
			&log.EmployeeID,
			&log.EmployeeName,
			&log.DepartementName,
			&maxIn,
			&maxOut,
			&clockIn,
			&clockOut,
			&log.DateAttendance,
		); err != nil {
			return nil, err
		}

		if clockIn.Valid {
			t := clockIn.Time
			log.ClockIn = &t
		}
		if clockOut.Valid {
			t := clockOut.Time
			log.ClockOut = &t
		}
		if maxIn.Valid {
			t := maxIn.Time
			log.MaxClockInTime = &t
		}
		if maxOut.Valid {
			t := maxOut.Time
			log.MaxClockOutTime = &t
		}

		if log.ClockIn != nil && log.MaxClockInTime != nil {
			if log.ClockIn.After(time.Date(
				log.DateAttendance.Year(), log.DateAttendance.Month(), log.DateAttendance.Day(),
				log.MaxClockInTime.Hour(), log.MaxClockInTime.Minute(), 0, 0, log.ClockIn.Location(),
			)) {
				log.StatusClockIn = "Terlambat"
			} else {
				log.StatusClockIn = "Tepat Waktu"
			}
		} else {
			log.StatusClockIn = "-"
		}

		if log.ClockOut != nil && log.MaxClockOutTime != nil {
			if log.ClockOut.Before(time.Date(
				log.DateAttendance.Year(), log.DateAttendance.Month(), log.DateAttendance.Day(),
				log.MaxClockOutTime.Hour(), log.MaxClockOutTime.Minute(), 0, 0, log.ClockOut.Location(),
			)) {
				log.StatusClockOut = "Pulang Cepat"
			} else {
				log.StatusClockOut = "Normal"
			}
		} else {
			log.StatusClockOut = "-"
		}

		logs = append(logs, log)
	}
	return logs, nil
}
