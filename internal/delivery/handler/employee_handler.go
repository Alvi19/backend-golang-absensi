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

type EmployeeHandler struct {
	uc usecase.EmployeeUsecase
}

func NewEmployeeHandler(g *echo.Group, uc usecase.EmployeeUsecase) {
	h := &EmployeeHandler{uc}
	emp := g.Group("/employees")
	{
		emp.POST("", h.Create)
		emp.GET("", h.GetAll)
		emp.GET("/:id", h.GetByID)
		emp.PUT("/:id", h.Update)
		emp.DELETE("/:id", h.Delete)
	}
}

func (h *EmployeeHandler) Create(c echo.Context) error {
	var req request.CreateEmployeeRequest
	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format")
	}

	if err := utils.Validate.Struct(req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
	}

	e := domain.Employee{
		EmployeeID:    req.EmployeeID,
		DepartementID: req.DepartementID,
		Name:          req.Name,
		Address:       req.Address,
	}

	if err := h.uc.CreateEmployee(&e); err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
	}

	return utils.CreatedResponse(c, "Employee created successfully", e)
}

func (h *EmployeeHandler) GetAll(c echo.Context) error {
	data, err := h.uc.GetEmployees()
	if err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "List of employees", data)
}

func (h *EmployeeHandler) GetByID(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	data, err := h.uc.GetEmployeeByID(id)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusNotFound, "Employee not found")
	}
	return utils.SuccessResponse(c, "Employee detail", data)
}

func (h *EmployeeHandler) Update(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	var req request.UpdateEmployeeRequest

	if err := c.Bind(&req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request format")
	}

	if err := utils.Validate.Struct(req); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
	}

	e := domain.Employee{
		ID:            id,
		EmployeeID:    req.EmployeeID,
		DepartementID: req.DepartementID,
		Name:          req.Name,
		Address:       req.Address,
	}

	if err := h.uc.UpdateEmployee(&e); err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
	}

	return utils.SuccessResponse(c, "Employee updated successfully", e)
}

func (h *EmployeeHandler) Delete(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.uc.DeleteEmployee(id); err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "Employee deleted successfully", nil)
}
