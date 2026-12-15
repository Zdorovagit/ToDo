package users

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/Zdorovagit/ToDo/internal/models"
)

type TokenGenerator func(username, password, email string) (string, error)

type UserHandler interface {
	Logging(email, password string) (string, error)
	Register(username, password, email string) (sql.Result, error)
}

type UserTransport struct {
	UH UserHandler
}

func (ut *UserTransport) HandleLogIn(w http.ResponseWriter, r *http.Request) {
	var user models.User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	token, err := ut.UH.Logging(user.Email, user.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var success = fmt.Sprintf("Successful logging, welcome back, %s, your personal token for another 15 minutes: %s",
		user.Name, token)
	err = json.NewEncoder(w).Encode(success)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (ut *UserTransport) HandleRegistration(w http.ResponseWriter, r *http.Request) {
	var user models.User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	res, err := ut.UH.Register(user.Name, user.Password, user.Email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	err = json.NewEncoder(w).Encode(res)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func NewUserRoute(uh *UserTransport) *http.ServeMux {
	var route = http.NewServeMux()

	route.HandleFunc("POST /users/login", uh.HandleLogIn)
	route.HandleFunc("POST /users/register", uh.HandleRegistration)
	return route
}
