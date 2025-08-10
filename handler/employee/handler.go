package employee

import (
	"net/http"
	"strconv"

	"github.com/brajes/hsi-snbox-rest-api/handler/employee/request"
	"github.com/brajes/hsi-snbox-rest-api/handler/employee/response"
	"github.com/brajes/hsi-snbox-rest-api/service/employee"
	"github.com/brajes/hsi-snbox-rest-api/service/employee/model"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	EmployeeService employee.Service
}

func NewHandler(employeeService employee.Service) *Handler {
	return &Handler{employeeService}
}

func (h *Handler) RegisterPath(e *echo.Group) {
	e.GET("/employees", h.GetAllEmployees)
	e.POST("/employees", h.CreateEmployee)
	e.PUT("/employees/:id", h.UpdateEmployee)
}

func (h *Handler) GetAllEmployees(c echo.Context) (err error) {
	employees, err := h.EmployeeService.GetAllEmployees()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to fetch employees"})
	}
	var employeesResponse []response.Employee
	for _, item := range employees {
		employeesResponse = append(employeesResponse, response.Employee{ID: item.ID, FirstName: item.FirstName, JobDescription: item.JobDescription, UserID: item.ID})
	}
	return c.JSON(http.StatusOK, employeesResponse)
}

func (h *Handler) CreateEmployee(c echo.Context) (err error) {
	var employeeInput request.EmployeeInput
	if err := c.Bind(&employeeInput); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid json format"})
	}

	newEmployee := model.Employee{
		FirstName:      employeeInput.FirstName,
		JobDescription: employeeInput.JobDescription,
		SignDate:       employeeInput.SignDate,
		UserID:         employeeInput.UserID,
	}

	if err := h.EmployeeService.CreateEmployee(newEmployee); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"string": "failed to create employee"})
	}

	return c.JSON(http.StatusNoContent, nil)
}

func (h *Handler) UpdateEmployee(c echo.Context) error {
	var employeeInput request.EmployeeInput
	if err := c.Bind(&employeeInput); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Invalid params"})
	}
	employees, _ := h.EmployeeService.GetAllEmployees()
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	for i := 0; i < len(employees); i++ {
		if employees[i].ID == id {
			empModel := &employees[i]
			empModel.JobDescription = employeeInput.JobDescription
			break
		}
	}

	return nil
}
