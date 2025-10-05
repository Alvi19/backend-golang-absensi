package handler

import (
	"net/http"
	"strconv"

	"github.com/Alvi19/backend-golang-test/internal/usecase"
	"github.com/Alvi19/backend-golang-test/internal/utils"
	"github.com/labstack/echo/v4"
)

type AttendanceLogHandler struct {
	uc usecase.AttendanceLogUsecase
}

func NewAttendanceLogHandler(g *echo.Group, uc usecase.AttendanceLogUsecase) {
	h := &AttendanceLogHandler{uc}
	r := g.Group("/attendance/logs")
	{
		r.GET("", h.GetLogs)
	}
}

// GetLogs
func (h *AttendanceLogHandler) GetLogs(c echo.Context) error {
	date := c.QueryParam("date")
	deptIDParam := c.QueryParam("departement_id")

	var deptID int
	if deptIDParam != "" {
		id, err := strconv.Atoi(deptIDParam)
		if err != nil {
			return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid departement_id")
		}
		deptID = id
	}

	if date == "" {
		return utils.ErrorResponse(c, http.StatusBadRequest, "date is required (format: YYYY-MM-DD)")
	}

	data, err := h.uc.GetLogs(date, deptID)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
	}

	return utils.SuccessResponse(c, "Attendance log list", data)
}
