package todo

import (
	"todo-list-api/domain"
	"todo-list-api/util"
	"encoding/json"
	"net/http"
)

type ReqCreateTodo struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (h *Handler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	userID, ok := util.GetUserID(r.Context())
	if !ok {
		util.SendError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req ReqCreateTodo
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		util.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Title == "" {
		util.SendError(w, http.StatusBadRequest, "Title is required")
		return
	}

	t, err := h.svc.Create(domain.Todo{
		Title:       req.Title,
		Description: req.Description,
		UserID:      userID,
	})
	if err != nil {
		util.SendError(w, http.StatusInternalServerError, err.Error())
		return
	}

	util.SendData(w, http.StatusCreated, t)
}
