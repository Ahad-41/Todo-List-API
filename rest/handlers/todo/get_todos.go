package todo

import (
	"todo-list-api/util"
	"net/http"
	"strconv"
)

func (h *Handler) GetTodos(w http.ResponseWriter, r *http.Request) {
	userID, ok := util.GetUserID(r.Context())
	if !ok {
		util.SendError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	page, _ := strconv.Atoi(pageStr)
	if page <= 0 {
		page = 1
	}

	limit, _ := strconv.Atoi(limitStr)
	if limit <= 0 {
		limit = 10
	}

	todos, total, err := h.svc.List(userID, page, limit)
	if err != nil {
		util.SendError(w, http.StatusInternalServerError, err.Error())
		return
	}

	util.SendData(w, http.StatusOK, map[string]any{
		"data":  todos,
		"page":  page,
		"limit": limit,
		"total": total,
	})
}
