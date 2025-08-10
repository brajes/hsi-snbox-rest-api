package employee

import (
	"github.com/brajes/hsi-snbox-rest-api/service/employee/model"
	"github.com/brajes/hsi-snbox-rest-api/service/employee/repository"
)

type Service interface {
	CreateEmployee(e model.Employee) (err error)
	GetAllEmployees() (employees []model.Employee, err error)
	UpdateEmployee(e model.Employee) (err error)
}

type service struct {
	repo repository.Employee
}

func NewService(employeeRepo repository.Employee) Service {
	return &service{employeeRepo}
}

func (s *service) CreateEmployee(e model.Employee) (err error) {
	return s.repo.CreateEmployee(e)
}

func (s *service) GetAllEmployees() (employees []model.Employee, err error) {
	return s.repo.GetAllEmployees()
}

func (s *service) UpdateEmployee(e model.Employee) (err error) {
	return s.repo.UpdateEmployee(e)
}
