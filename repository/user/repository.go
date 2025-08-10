package user

import (
	"fmt"
	"github.com/brajes/hsi-snbox-rest-api/service/user/model"
)

type Repository struct {
	ModelUserList *[]model.User
	NextID        int64
}

func NewRepository(modelUserList *[]model.User) *Repository {
	return &Repository{modelUserList, 0}
}

func (r *Repository) CreateUser(u model.User) (err error) {
	r.NextID = r.NextID + 1
	u.ID = r.NextID
	*r.ModelUserList = append(*r.ModelUserList, u)
	return nil
}

func (r *Repository) GetAllUsers() (users []model.User, err error) {
	if r.ModelUserList == nil {
		return nil, nil
	}
	return *r.ModelUserList, nil
}

func (r *Repository) UpdateUser(u model.User) (err error) {
	fmt.Println(u)
	for i, user := range *r.ModelUserList {
		if user.ID == u.ID {
			(*r.ModelUserList)[i] = u
			return nil
		}
	}
	return nil
}
