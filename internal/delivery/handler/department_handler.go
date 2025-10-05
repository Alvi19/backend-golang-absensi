package handler

import (
	"net/http"
	"strconv"

	"github.com/Alvi19/backend-golang-test/internal/delivery/request"
	"github.com/Alvi19/backend-golang-test/internal/domain"
	"github.com/Alvi19/backend-golang-test/internal/usecase"
	"github.com/Alvi19/backend-golang-test/internal/utils"
	"github.com/labstack/echo/v4"
)

type DepartementHandler struct {
	uc usecase.DepartementUsecase
}

func NewDepartementHandler(g *echo.Group, uc usecase.DepartementUsecase) {
	h := &DepartementHandler{uc}

	dept := g.Group("/departements")
	{
		dept.POST("", h.Create)
		dept.GET("", h.GetAll)
		dept.GET("/:id", h.GetByID)
		dept.PUT("/:id", h.Update)
		dept.DELETE("/:id", h.Delete)
	}
}

func (h *DepartementHandler) Create(c echo.Context) error {
	var req request.CreateDepartementRequest
	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid JSON format")
	}
	if err := utils.Validate.Struct(req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
	}

	d := domain.Departement{
		DepartementName: req.DepartementName,
		MaxClockInTime:  req.MaxClockInTime,
		MaxClockOutTime: req.MaxClockOutTime,
	}

	if err := h.uc.CreateDepartement(&d); err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
	}

	return utils.CreatedResponse(c, "Departement created successfully", d)
}

func (h *DepartementHandler) GetAll(c echo.Context) error {
	data, err := h.uc.GetDepartements()
	if err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "List of departements", data)
}

func (h *DepartementHandler) GetByID(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	data, err := h.uc.GetDepartementByID(id)

	if err != nil {
		return utils.ErrorResponse(c, http.StatusNotFound, "Departement not found")
	}

	return utils.SuccessResponse(c, "Departement detail", data)
}

func (h *DepartementHandler) Update(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	var req request.UpdateDepartementRequest

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid JSON format")
	}
	if err := utils.Validate.Struct(req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
	}

	d := domain.Departement{
		ID:              id,
		DepartementName: req.DepartementName,
		MaxClockInTime:  req.MaxClockInTime,
		MaxClockOutTime: req.MaxClockOutTime,
	}

	if err := h.uc.UpdateDepartement(&d); err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
	}

	return utils.SuccessResponse(c, "Departement updated successfully", d)

}

func (h *DepartementHandler) Delete(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.uc.DeleteDepartement(id); err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "Departement deleted successfully", nil)
}
