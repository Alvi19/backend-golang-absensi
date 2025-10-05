package usecase

import (
	"github.com/Alvi19/backend-golang-test/internal/domain"
	"github.com/Alvi19/backend-golang-test/internal/repository"
)

type EmployeeUsecase interface {
	CreateEmployee(e *domain.Employee) error
	GetEmployees() ([]domain.Employee, error)
	GetEmployeeByID(id int) (*domain.Employee, error)
	UpdateEmployee(e *domain.Employee) error
	DeleteEmployee(id int) error
}

type employeeUsecase struct {
	repo repository.EmployeeRepository
}

func NewEmployeeUsecase(r repository.EmployeeRepository) EmployeeUsecase {
	return &employeeUsecase{r}
}

func (u *employeeUsecase) CreateEmployee(e *domain.Employee) error {
	return u.repo.Create(e)
}

func (u *employeeUsecase) GetEmployees() ([]domain.Employee, error) {
	return u.repo.GetAll()
}

func (u *employeeUsecase) GetEmployeeByID(id int) (*domain.Employee, error) {
	return u.repo.GetByID(id)
}

func (u *employeeUsecase) UpdateEmployee(e *domain.Employee) error {
	return u.repo.Update(e)
}

func (u *employeeUsecase) DeleteEmployee(id int) error {
	return u.repo.Delete(id)
}
