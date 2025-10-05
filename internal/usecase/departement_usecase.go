package usecase

import (
	"errors"

	"github.com/Alvi19/backend-golang-test/internal/domain"
	"github.com/Alvi19/backend-golang-test/internal/repository"
)

type DepartementUsecase interface {
	CreateDepartement(d *domain.Departement) error
	GetDepartements() ([]domain.Departement, error)
	GetDepartementByID(id int) (*domain.Departement, error)
	UpdateDepartement(d *domain.Departement) error
	DeleteDepartement(id int) error
}

type departementUsecase struct {
	repo repository.DepartementRepository
}

func NewDepartementUsecase(r repository.DepartementRepository) DepartementUsecase {
	return &departementUsecase{r}
}

func (u *departementUsecase) CreateDepartement(d *domain.Departement) error {
	if d.MaxClockInTime >= d.MaxClockOutTime {
		return errors.New("max_clock_in_time must be earlier than max_clock_out_time")
	}

	all, err := u.repo.GetAll()
	if err != nil {
		return err
	}
	for _, dept := range all {
		if dept.DepartementName == d.DepartementName {
			return errors.New("department name already exists")
		}
	}

	return u.repo.Create(d)
}

func (u *departementUsecase) GetDepartements() ([]domain.Departement, error) {
	return u.repo.GetAll()
}

func (u *departementUsecase) GetDepartementByID(id int) (*domain.Departement, error) {
	return u.repo.GetByID(id)
}

func (u *departementUsecase) UpdateDepartement(d *domain.Departement) error {
	old, err := u.repo.GetByID(d.ID)
	if err != nil {
		return err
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

	return u.repo.Update(d)
}

func (u *departementUsecase) DeleteDepartement(id int) error {
	return u.repo.Delete(id)
}
