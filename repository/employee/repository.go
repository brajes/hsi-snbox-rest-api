package employee

import (
	"github.com/brajes/hsi-snbox-rest-api/service/employee/model"
)

type Repository struct {
	ModelEmployeeList *[]model.Employee
	NextID            int64
}

func NewRepository(modelEmployeeList *[]model.Employee) *Repository {
	return &Repository{modelEmployeeList, 0}
}

func (r *Repository) CreateEmployee(e model.Employee) (err error) {
	r.NextID = r.NextID + 1
	e.ID = r.NextID
	*r.ModelEmployeeList = append(*r.ModelEmployeeList, e)
	return nil
}

func (r *Repository) GetAllEmployees() (employees []model.Employee, err error) {
	if r.ModelEmployeeList == nil {
		return nil, nil
	}

	return *r.ModelEmployeeList, nil
}

func (r *Repository) UpdateEmployee(e model.Employee) (err error) {
	for i, emp := range *r.ModelEmployeeList {
		if emp.ID == e.ID {
			(*r.ModelEmployeeList)[i] = e
			return nil
		}
	}
	return nil
}
