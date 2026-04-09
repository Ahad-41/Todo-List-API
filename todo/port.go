package todo

import (
	"todo-list-api/domain"
	todoHandler "todo-list-api/rest/handlers/todo"
)

type Service interface {
	todoHandler.Service
}

type TodoRepo interface {
	Create(t domain.Todo) (*domain.Todo, error)
	GetByID(id int) (*domain.Todo, error)
	List(userID int, page, limit int) ([]*domain.Todo, int, error)
	Update(t domain.Todo) (*domain.Todo, error)
	Delete(id, userID int) error
}
