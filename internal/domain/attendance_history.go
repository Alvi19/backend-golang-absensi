package domain

import "time"

type AttendanceHistory struct {
	ID             int       `json:"id"`
	EmployeeID     string    `json:"employee_id"`
	AttendanceID   string    `json:"attendance_id"`
	DateAttendance time.Time `json:"date_attendance"`
	AttendanceType int       `json:"attendance_type"`
	Description    string    `json:"description"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
