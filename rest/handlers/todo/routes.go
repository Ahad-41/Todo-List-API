package todo

import (
	"net/http"
	middleware "todo-list-api/rest/middlewares"
)

func (h *Handler) RegisterRoutes(mux *http.ServeMux, manager *middleware.Manager) {
	mux.Handle("POST /todos", manager.WithAuth(http.HandlerFunc(h.CreateTodo)))
	mux.Handle("GET /todos", manager.WithAuth(http.HandlerFunc(h.GetTodos)))
	mux.Handle("GET /todos/{id}", manager.WithAuth(http.HandlerFunc(h.GetTodo)))
	mux.Handle("PUT /todos/{id}", manager.WithAuth(http.HandlerFunc(h.UpdateTodo)))
	mux.Handle("DELETE /todos/{id}", manager.WithAuth(http.HandlerFunc(h.DeleteTodo)))
}
