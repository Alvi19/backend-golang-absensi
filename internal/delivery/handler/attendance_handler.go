package handler

import (
	"net/http"

	"github.com/Alvi19/backend-golang-test/internal/delivery/request"
	"github.com/Alvi19/backend-golang-test/internal/domain"
	"github.com/Alvi19/backend-golang-test/internal/usecase"
	"github.com/Alvi19/backend-golang-test/internal/utils"
	"github.com/labstack/echo/v4"
)

type AttendanceHandler struct {
	uc usecase.AttendanceUsecase
}

func NewAttendanceHandler(g *echo.Group, uc usecase.AttendanceUsecase) {
	h := &AttendanceHandler{uc}
	r := g.Group("/attendance")
	{
		r.POST("/clock-in", h.ClockIn)
		r.PUT("/clock-out", h.ClockOut)
		r.GET("", h.GetAll)
		// r.GET("/:attendance_id", h.GetByID)
	}
}

func (h *AttendanceHandler) ClockIn(c echo.Context) error {
	var req request.ClockInRequest
	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid input")
	}
	if err := utils.Validate.Struct(req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
	}

	a := domain.Attendance{
		EmployeeID:   req.EmployeeID,
		AttendanceID: req.AttendanceID,
	}
	if err := h.uc.ClockIn(&a); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
	}
	return utils.CreatedResponse(c, "Clock-in successful", a)
}

func (h *AttendanceHandler) ClockOut(c echo.Context) error {
	var req request.ClockOutRequest
	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid input")
	}
	if err := utils.Validate.Struct(req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
	}

	a := domain.Attendance{
		EmployeeID:   req.EmployeeID,
		AttendanceID: req.AttendanceID,
	}
	if err := h.uc.ClockOut(&a); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
	}
	return utils.SuccessResponse(c, "Clock-out successful", a)
}

func (h *AttendanceHandler) GetAll(c echo.Context) error {
	data, err := h.uc.GetAll()
	if err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "List of attendance", data)
}

// func (h *AttendanceHandler) GetByID(c echo.Context) error {
// 	id := c.Param("attendance_id")
// 	data, err := h.uc.GetByID(id)
// 	if err != nil {
// 		return utils.ErrorResponse(c, http.StatusNotFound, "Attendance not found")
// 	}
// 	return utils.SuccessResponse(c, "Attendance detail", data)
// }
