package handler

import (
	"encoding/json"
	"net/http"

	application "go-template/internal/application/user"
)

type UserHandler struct {
	app *application.AppService
}

func NewUserHandler(app *application.AppService) *UserHandler {
	return &UserHandler{app: app}
}

func (h *UserHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /users", h.create)
}

func (h *UserHandler) create(w http.ResponseWriter, r *http.Request) {
	var req application.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	resp, err := h.app.CreateUser(r.Context(), &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}
