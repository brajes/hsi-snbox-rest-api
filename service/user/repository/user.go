package repository

import "github.com/brajes/hsi-snbox-rest-api/service/user/model"

type User interface {
	CreateUser(u model.User) (err error)
	GetAllUsers() (users []model.User, err error)
	UpdateUser(u model.User) (err error)
}
