package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/KidooSama/api-rest-stockit/internal/models"
)

func (h Handlers) RegisterUserEndpoints() {
	http.HandleFunc("GET /users", h.GetAllUsers)
	http.HandleFunc("POST /users", h.addUser)
}

func (h Handlers) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	users := h.useCases.GetAll()
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(users)
}

func (h Handlers) addUser(w http.ResponseWriter, r *http.Request) {

	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrorResponse{Reason: err.Error()})
		return
	}
	//verificar tipo do erro e dar status code apracada um
	id, err := h.useCases.Add(req)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.ErrorResponse{Reason: err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.CreateUserResponse{NewUserID: id})
}
