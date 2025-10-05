package domain

type Employee struct {
	ID            int          `json:"id"`
	EmployeeID    string       `json:"employee_id"`
	DepartementID int          `json:"departement_id"`
	Name          string       `json:"name"`
	Address       string       `json:"address"`
	CreatedAt     string       `json:"created_at"`
	UpdatedAt     string       `json:"updated_at"`
	Departement   *Departement `json:"departement,omitempty"`
}
