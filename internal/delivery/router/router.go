package router

import (
	"database/sql"

	"github.com/Alvi19/backend-golang-test/internal/config"
	"github.com/Alvi19/backend-golang-test/internal/delivery/handler"
	"github.com/Alvi19/backend-golang-test/internal/repository"
	"github.com/Alvi19/backend-golang-test/internal/usecase"

	"github.com/labstack/echo/v4"
)

func NewRouter(e *echo.Echo, cfg *config.Config, db *sql.DB) {
	api := e.Group("/api/v1")

	// Department
	deptRepo := repository.NewDepartementRepository(db)
	deptUC := usecase.NewDepartementUsecase(deptRepo)
	handler.NewDepartementHandler(api, deptUC)

	// Employee
	empRepo := repository.NewEmployeeRepository(db)
	empUC := usecase.NewEmployeeUsecase(empRepo)
	handler.NewEmployeeHandler(api, empUC)

	// Attendance
	attRepo := repository.NewAttendanceRepository(db)
	historyRepo := repository.NewAttendanceHistoryRepository(db)
	attUC := usecase.NewAttendanceUsecase(attRepo, historyRepo)
	handler.NewAttendanceHandler(api, attUC)

	// Attendance Log
	logRepo := repository.NewAttendanceLogRepository(db)
	logUC := usecase.NewAttendanceLogUsecase(logRepo)
	handler.NewAttendanceLogHandler(api, logUC)

}
