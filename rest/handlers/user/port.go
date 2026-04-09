package user

import "todo-list-api/domain"

type Service interface {
	Register(user domain.User) (string, error)
	Login(email, password string) (string, error)
}