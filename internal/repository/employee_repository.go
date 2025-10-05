package repository

import (
	"database/sql"
	"fmt"

	"github.com/Alvi19/backend-golang-test/internal/domain"
)

type EmployeeRepository interface {
	Create(e *domain.Employee) error
	GetAll() ([]domain.Employee, error)
	GetByID(id int) (*domain.Employee, error)
	Update(e *domain.Employee) error
	Delete(id int) error
}

type employeeRepository struct {
	db *sql.DB
}

func NewEmployeeRepository(db *sql.DB) EmployeeRepository {
	return &employeeRepository{db}
}

// CREATE
func (r *employeeRepository) Create(e *domain.Employee) error {
	query := `
		INSERT INTO employee (employee_id, departement_id, name, address, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		RETURNING id,
		          TO_CHAR(created_at, 'YYYY-MM-DD HH24:MI:SS') AS created_at,
		          TO_CHAR(updated_at, 'YYYY-MM-DD HH24:MI:SS') AS updated_at
	`
	return r.db.QueryRow(query, e.EmployeeID, e.DepartementID, e.Name, e.Address).
		Scan(&e.ID, &e.CreatedAt, &e.UpdatedAt)
}

// GET ALL
func (r *employeeRepository) GetAll() ([]domain.Employee, error) {
	rows, err := r.db.Query(`
		SELECT 
			e.id,
			e.employee_id,
			e.departement_id,
			e.name,
			e.address,
			TO_CHAR(e.created_at, 'YYYY-MM-DD HH24:MI:SS') AS created_at,
			TO_CHAR(e.updated_at, 'YYYY-MM-DD HH24:MI:SS') AS updated_at,
			d.id AS dept_id,
			d.departement_name,
			TO_CHAR(d.max_clock_in_time, 'HH24:MI:SS') AS max_clock_in_time,
			TO_CHAR(d.max_clock_out_time, 'HH24:MI:SS') AS max_clock_out_time
		FROM employee e
		LEFT JOIN departement d ON e.departement_id = d.id
		ORDER BY e.id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []domain.Employee
	for rows.Next() {
		var e domain.Employee
		var dept domain.Departement

		err := rows.Scan(
			&e.ID,
			&e.EmployeeID,
			&e.DepartementID,
			&e.Name,
			&e.Address,
			&e.CreatedAt,
			&e.UpdatedAt,
			&dept.ID,
			&dept.DepartementName,
			&dept.MaxClockInTime,
			&dept.MaxClockOutTime,
		)
		if err != nil {
			return nil, err
		}

		e.Departement = &dept
		employees = append(employees, e)
	}
	return employees, nil
}

// GET BY ID
func (r *employeeRepository) GetByID(id int) (*domain.Employee, error) {
	var e domain.Employee
	var dept domain.Departement

	err := r.db.QueryRow(`
		SELECT 
			e.id,
			e.employee_id,
			e.departement_id,
			e.name,
			e.address,
			TO_CHAR(e.created_at, 'YYYY-MM-DD HH24:MI:SS') AS created_at,
			TO_CHAR(e.updated_at, 'YYYY-MM-DD HH24:MI:SS') AS updated_at,
			d.id AS dept_id,
			d.departement_name,
			TO_CHAR(d.max_clock_in_time, 'HH24:MI:SS') AS max_clock_in_time,
			TO_CHAR(d.max_clock_out_time, 'HH24:MI:SS') AS max_clock_out_time
		FROM employee e
		LEFT JOIN departement d ON e.departement_id = d.id
		WHERE e.id = $1
	`, id).Scan(
		&e.ID,
		&e.EmployeeID,
		&e.DepartementID,
		&e.Name,
		&e.Address,
		&e.CreatedAt,
		&e.UpdatedAt,
		&dept.ID,
		&dept.DepartementName,
		&dept.MaxClockInTime,
		&dept.MaxClockOutTime,
	)

	if err != nil {
		return nil, err
	}

	e.Departement = &dept
	return &e, nil
}

// UPDATE
func (r *employeeRepository) Update(e *domain.Employee) error {
	old, err := r.GetByID(e.ID)
	if err != nil {
		return fmt.Errorf("employee not found: %w", err)
	}

	if e.EmployeeID == "" {
		e.EmployeeID = old.EmployeeID
	}
	if e.DepartementID == 0 {
		e.DepartementID = old.DepartementID
	}
	if e.Name == "" {
		e.Name = old.Name
	}
	if e.Address == "" {
		e.Address = old.Address
	}

	query := `
		UPDATE employee 
		SET employee_id=$1, departement_id=$2, name=$3, address=$4, updated_at=NOW()
		WHERE id=$5
	`
	_, err = r.db.Exec(query, e.EmployeeID, e.DepartementID, e.Name, e.Address, e.ID)
	return err
}

// DELETE
func (r *employeeRepository) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM employee WHERE id=$1`, id)
	return err
}

// GET BY
func (r *employeeRepository) GetByCode(employeeCode string) (*domain.Employee, error) {
	var e domain.Employee
	err := r.db.QueryRow(`
		SELECT id, employee_id, departement_id, name, address, created_at, updated_at
		FROM employee
		WHERE employee_id = $1
	`, employeeCode).Scan(&e.ID, &e.EmployeeID, &e.DepartementID, &e.Name, &e.Address, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &e, nil
}
