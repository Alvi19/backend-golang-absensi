package usecase

import (
	"errors"
	"time"

	"github.com/Alvi19/backend-golang-test/internal/domain"
	"github.com/Alvi19/backend-golang-test/internal/repository"
)

type AttendanceUsecase interface {
	ClockIn(a *domain.Attendance) error
	ClockOut(a *domain.Attendance) error
	GetAll() ([]domain.Attendance, error)
	GetByID(attendanceID string) (*domain.Attendance, error)
}

type attendanceUsecase struct {
	attendanceRepo repository.AttendanceRepository
	historyRepo    repository.AttendanceHistoryRepository
}

func NewAttendanceUsecase(aRepo repository.AttendanceRepository, hRepo repository.AttendanceHistoryRepository) AttendanceUsecase {
	return &attendanceUsecase{
		attendanceRepo: aRepo,
		historyRepo:    hRepo,
	}
}

func (u *attendanceUsecase) ClockIn(a *domain.Attendance) error {
	existing, _ := u.attendanceRepo.GetByID(a.AttendanceID)
	if existing != nil && !existing.ClockIn.IsZero() {
		return errors.New("already clocked in")
	}

	if err := u.attendanceRepo.CreateClockIn(a); err != nil {
		return err
	}

	history := domain.AttendanceHistory{
		EmployeeID:     a.EmployeeID,
		AttendanceID:   a.AttendanceID,
		AttendanceType: 1,
		Description:    "Clock In",
	}
	return u.historyRepo.Create(&history)
}

func (u *attendanceUsecase) ClockOut(a *domain.Attendance) error {
	existing, err := u.attendanceRepo.GetByID(a.AttendanceID)
	if err != nil {
		return errors.New("attendance not found")
	}

	if existing.ClockOut != nil {
		return errors.New("already clocked out")
	}

	now := time.Now()
	a.ClockOut = &now

	if err := u.attendanceRepo.UpdateClockOut(a); err != nil {
		return err
	}

	history := domain.AttendanceHistory{
		EmployeeID:     a.EmployeeID,
		AttendanceID:   a.AttendanceID,
		AttendanceType: 2,
		Description:    "Clock Out",
	}
	return u.historyRepo.Create(&history)
}

func (u *attendanceUsecase) GetAll() ([]domain.Attendance, error) {
	return u.attendanceRepo.GetAll()
}

func (u *attendanceUsecase) GetByID(attendanceID string) (*domain.Attendance, error) {
	return u.attendanceRepo.GetByID(attendanceID)
}
