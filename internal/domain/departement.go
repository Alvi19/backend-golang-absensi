package domain

type Departement struct {
	ID              int    `json:"id"`
	DepartementName string `json:"departement_name"`
	MaxClockInTime  string `json:"max_clock_in_time"`
	MaxClockOutTime string `json:"max_clock_out_time"`
}
