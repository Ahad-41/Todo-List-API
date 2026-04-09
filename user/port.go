package user

import (
	"todo-list-api/domain"
	userHandler "todo-list-api/rest/handlers/user"
)

type Service interface {
	userHandler.Service
}

type UserRepo interface {
	Create(user domain.User) (*domain.User, error)
	FindByEmail(email string) (*domain.User, error)
}
