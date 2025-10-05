package domain

import "time"

type AttendanceLog struct {
	EmployeeID      string     `json:"employee_id"`
	EmployeeName    string     `json:"employee_name"`
	DepartementName string     `json:"departement_name"`
	ClockIn         *time.Time `json:"clock_in,omitempty"`
	ClockOut        *time.Time `json:"clock_out,omitempty"`
	MaxClockInTime  *time.Time `json:"max_clock_in_time,omitempty"`
	MaxClockOutTime *time.Time `json:"max_clock_out_time,omitempty"`
	StatusClockIn   string     `json:"status_clock_in"`
	StatusClockOut  string     `json:"status_clock_out"`
	DateAttendance  time.Time  `json:"date_attendance"`
}
