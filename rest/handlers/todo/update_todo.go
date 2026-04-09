package todo

import (
	"todo-list-api/domain"
	"todo-list-api/util"
	"encoding/json"
	"net/http"
	"strconv"
)

func (h *Handler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	userID, ok := util.GetUserID(r.Context())
	if !ok {
		util.SendError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		util.SendError(w, http.StatusBadRequest, "Invalid todo ID")
		return
	}

	var req ReqCreateTodo
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		util.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	t, err := h.svc.Update(domain.Todo{
		ID:          id,
		Title:       req.Title,
		Description: req.Description,
		UserID:      userID,
	})
	if err != nil {
		if err.Error() == "forbidden" {
			util.SendError(w, http.StatusForbidden, "Forbidden")
			return
		}
		util.SendError(w, http.StatusInternalServerError, err.Error())
		return
	}

	util.SendData(w, http.StatusOK, t)
}
