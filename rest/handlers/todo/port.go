package todo

import "todo-list-api/domain"

type Service interface {
	Create(t domain.Todo) (*domain.Todo, error)
	List(userID, page, limit int) ([]*domain.Todo, int, error)
	Update(t domain.Todo) (*domain.Todo, error)
	Delete(id, userID int) error
	GetByID(id, userID int) (*domain.Todo, error)
}
