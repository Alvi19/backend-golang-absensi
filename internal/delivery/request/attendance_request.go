package request

type ClockInRequest struct {
	EmployeeID   string `json:"employee_id" validate:"required"`
	AttendanceID string `json:"attendance_id" validate:"required"`
}

type ClockOutRequest struct {
	EmployeeID   string `json:"employee_id" validate:"required"`
	AttendanceID string `json:"attendance_id" validate:"required"`
}
