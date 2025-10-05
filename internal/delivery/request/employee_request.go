package request

type CreateEmployeeRequest struct {
	EmployeeID    string `json:"employee_id" validate:"required"`
	DepartementID int    `json:"departement_id" validate:"required"`
	Name          string `json:"name" validate:"required,min=3"`
	Address       string `json:"address" validate:"required"`
}

type UpdateEmployeeRequest struct {
	EmployeeID    string `json:"employee_id" validate:"omitempty"`
	DepartementID int    `json:"departement_id" validate:"omitempty"`
	Name          string `json:"name" validate:"omitempty,min=3"`
	Address       string `json:"address" validate:"omitempty"`
}
