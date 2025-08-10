package repository

import "github.com/brajes/hsi-snbox-rest-api/service/employee/model"

type Employee interface {
	CreateEmployee(e model.Employee) (err error)
	GetAllEmployees() (employees []model.Employee, err error)
	UpdateEmployee(e model.Employee) (err error)
}
