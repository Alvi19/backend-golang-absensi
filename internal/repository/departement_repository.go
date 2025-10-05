package repository

import (
	"database/sql"
	"fmt"

	"github.com/Alvi19/backend-golang-test/internal/domain"
)

type DepartementRepository interface {
	Create(d *domain.Departement) error
	GetAll() ([]domain.Departement, error)
	GetByID(id int) (*domain.Departement, error)
	Update(d *domain.Departement) error
	Delete(id int) error
}

type departementRepository struct {
	db *sql.DB
}

func NewDepartementRepository(db *sql.DB) DepartementRepository {
	return &departementRepository{db}
}

func (r *departementRepository) Create(d *domain.Departement) error {
	query := `
		INSERT INTO departement (departement_name, max_clock_in_time, max_clock_out_time)
		VALUES ($1, $2, $3)
		RETURNING id`
	return r.db.QueryRow(query, d.DepartementName, d.MaxClockInTime, d.MaxClockOutTime).Scan(&d.ID)

}

func (r *departementRepository) GetAll() ([]domain.Departement, error) {
	query := `
		SELECT 
			id,
			departement_name,
			TO_CHAR(max_clock_in_time, 'HH24:MI:SS') AS max_clock_in_time,
			TO_CHAR(max_clock_out_time, 'HH24:MI:SS') AS max_clock_out_time
		FROM departement
		ORDER BY id ASC
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query departements: %w", err)
	}
	defer rows.Close()

	var departements []domain.Departement
	for rows.Next() {
		var d domain.Departement
		if err := rows.Scan(&d.ID, &d.DepartementName, &d.MaxClockInTime, &d.MaxClockOutTime); err != nil {
			return nil, fmt.Errorf("failed to scan departement: %w", err)
		}
		departements = append(departements, d)
	}

	return departements, nil
}

func (r *departementRepository) GetByID(id int) (*domain.Departement, error) {
	var d domain.Departement
	err := r.db.QueryRow(`
		SELECT 
			id,
			departement_name,
			TO_CHAR(max_clock_in_time, 'HH24:MI:SS') AS max_clock_in_time,
			TO_CHAR(max_clock_out_time, 'HH24:MI:SS') AS max_clock_out_time
		FROM departement WHERE id=$1`, id).
		Scan(&d.ID, &d.DepartementName, &d.MaxClockInTime, &d.MaxClockOutTime)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *departementRepository) Update(d *domain.Departement) error {
	old, err := r.GetByID(d.ID)
	if err != nil {
		return fmt.Errorf("departement not found: %w", err)
	}

	if d.DepartementName == "" {
		d.DepartementName = old.DepartementName
	}
	if d.MaxClockInTime == "" {
		d.MaxClockInTime = old.MaxClockInTime
	}
	if d.MaxClockOutTime == "" {
		d.MaxClockOutTime = old.MaxClockOutTime
	}

	_, err = r.db.Exec(`
		UPDATE departement 
		SET departement_name=$1, max_clock_in_time=$2, max_clock_out_time=$3
		WHERE id=$4
	`, d.DepartementName, d.MaxClockInTime, d.MaxClockOutTime, d.ID)

	return err
}

func (r *departementRepository) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM departement WHERE id=$1`, id)
	return err
}
