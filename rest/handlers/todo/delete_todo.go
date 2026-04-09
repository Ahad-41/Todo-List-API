package todo

import (
	"todo-list-api/util"
	"net/http"
	"strconv"
)

func (h *Handler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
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

	err = h.svc.Delete(id, userID)
	if err != nil {
		if err.Error() == "forbidden" {
			util.SendError(w, http.StatusForbidden, "Forbidden")
			return
		}
		util.SendError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
