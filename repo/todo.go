package repo

import (
	"database/sql"
	"todo-list-api/domain"
	"todo-list-api/todo"

	"github.com/jmoiron/sqlx"
)

type TodoRepo interface {
	todo.TodoRepo
}

type todoRepo struct {
	db *sqlx.DB
}

func NewTodoRepo(db *sqlx.DB) TodoRepo {
	return &todoRepo{
		db: db,
	}
}

func (r *todoRepo) Create(t domain.Todo) (*domain.Todo, error) {
	query := `
		INSERT INTO todos (title, description, user_id)
		VALUES ($1, $2, $3)
		RETURNING id
	`
	err := r.db.QueryRow(query, t.Title, t.Description, t.UserID).Scan(&t.ID)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *todoRepo) GetByID(id int) (*domain.Todo, error) {
	var t domain.Todo
	query := `SELECT id, title, description, user_id FROM todos WHERE id = $1`
	err := r.db.Get(&t, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *todoRepo) List(userID int, page, limit int) ([]*domain.Todo, int, error) {
	var todos []*domain.Todo
	var total int

	countQuery := `SELECT COUNT(*) FROM todos WHERE user_id = $1`
	err := r.db.Get(&total, countQuery, userID)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT id, title, description, user_id
		FROM todos
		WHERE user_id = $1
		ORDER BY id DESC
		LIMIT $2 OFFSET $3
	`
	err = r.db.Select(&todos, query, userID, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, err
	}

	return todos, total, nil
}

func (r *todoRepo) Update(t domain.Todo) (*domain.Todo, error) {
	query := `
		UPDATE todos
		SET title = $1, description = $2
		WHERE id = $3 AND user_id = $4
	`
	_, err := r.db.Exec(query, t.Title, t.Description, t.ID, t.UserID)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *todoRepo) Delete(id, userID int) error {
	query := `DELETE FROM todos WHERE id = $1 AND user_id = $2`
	_, err := r.db.Exec(query, id, userID)
	return err
}
