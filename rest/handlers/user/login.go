package user

import (
	"todo-list-api/util"
	"encoding/json"
	"net/http"
)

type ReqLogin struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req ReqLogin
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		util.SendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" {
		util.SendError(w, http.StatusBadRequest, "Missing required fields")
		return
	}

	token, err := h.svc.Login(req.Email, req.Password)
	if err != nil {
		util.SendError(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	util.SendData(w, http.StatusOK, map[string]string{"token": token})
}
