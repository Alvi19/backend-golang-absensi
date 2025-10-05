package request

type CreateDepartementRequest struct {
	DepartementName string `json:"departement_name" validate:"required,min=2"`
	MaxClockInTime  string `json:"max_clock_in_time" validate:"required"`
	MaxClockOutTime string `json:"max_clock_out_time" validate:"required"`
}

type UpdateDepartementRequest struct {
	DepartementName string `json:"departement_name" validate:"omitempty,min=2"`
	MaxClockInTime  string `json:"max_clock_in_time" validate:"omitempty"`
	MaxClockOutTime string `json:"max_clock_out_time" validate:"omitempty"`
}
