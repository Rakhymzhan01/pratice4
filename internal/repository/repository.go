package repository

import (
	"os/user"
	"practice/pkg/modules"
)

type UserRepository interface {
	Getall() ([]modules.User, error)
	GetById(id int) (*modules.User, error)
	Create(user *modules.User) error
	update(user *modules.User) error
	Delete(id int) error
}

type Repository struct {
	UserRepository
}

func NewRepository() Repository {
	return &Repository{
		User: user.NewUserRepository(db),
	}
}
