package domain

import "time"

type Attendance struct {
	ID           int        `json:"id"`
	EmployeeID   string     `json:"employee_id"`
	AttendanceID string     `json:"attendance_id"`
	ClockIn      time.Time  `json:"clock_in"`
	ClockOut     *time.Time `json:"clock_out"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
