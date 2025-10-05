package usecase

import (
	"github.com/Alvi19/backend-golang-test/internal/domain"
	"github.com/Alvi19/backend-golang-test/internal/repository"
)

type AttendanceLogUsecase interface {
	GetLogs(date string, departementID int) ([]domain.AttendanceLog, error)
}

type attendanceLogUsecase struct {
	repo repository.AttendanceLogRepository
}

func NewAttendanceLogUsecase(repo repository.AttendanceLogRepository) AttendanceLogUsecase {
	return &attendanceLogUsecase{repo}
}

func (u *attendanceLogUsecase) GetLogs(date string, departementID int) ([]domain.AttendanceLog, error) {
	return u.repo.GetAttendanceLogs(date, departementID)
}
