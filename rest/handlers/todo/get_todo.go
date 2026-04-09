package todo

import (
	"net/http"
	"strconv"
	"todo-list-api/util"
)

func (h *Handler) GetTodo(w http.ResponseWriter, r *http.Request) {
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

	t, err := h.svc.GetByID(id, userID)
	if err != nil {
		if err.Error() == "todo not found" {
			util.SendError(w, http.StatusNotFound, "Todo not found")
			return
		}
		if err.Error() == "forbidden" {
			util.SendError(w, http.StatusForbidden, "Forbidden")
			return
		}
		util.SendError(w, http.StatusInternalServerError, err.Error())
		return
	}

	util.SendData(w, http.StatusOK, t)
}
