package todo

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/Zdorovagit/ToDo/internal/models"
)

type TodoHadler interface {
	HadleGetAllTasks(name string) ([]models.Task, error)
	HandlePostTask(id int, user_name, name string) (sql.Result, error)
	HandleUpdateTask(id int, newName string) (sql.Result, error)
	HandleDeleteTask(name string) (sql.Result, error)
	HandleGetHangingTasks() ([]string, error)
	HandleGetCompletedTasks() ([]string, error)
}

type TodoTransport struct {
	TH         TodoHadler
	TokenParse func(token string) (*models.Claims, error)
}

func (tt *TodoTransport) GetAllTasksHandler(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	token := strings.TrimPrefix(authHeader, "Bearer ")

	claims, err := tt.TokenParse(token)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	taskList, err := tt.TH.HadleGetAllTasks(claims.UserName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(taskList)
}

func (tt *TodoTransport) PostTaskHandler(w http.ResponseWriter, r *http.Request) {
	type taskpp struct {
		models.Task
		UserName string `json:"user-name"`
	}
	var data taskpp
	var err = json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	authHeader := r.Header.Get("Authorization")
	token := strings.TrimPrefix(authHeader, "Bearer ")

	claims, err := tt.TokenParse(token)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if claims == nil {
		http.Error(w, "Empty token claims", http.StatusUnauthorized)
		return
	}
	data.UserName = claims.UserName

	response, err := tt.TH.HandlePostTask(data.Id, data.UserName, data.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode("All went smoothly")
	log.Println(response)
}

func (tt *TodoTransport) PatchTaskHandler(w http.ResponseWriter, r *http.Request) {
	var data models.Task
	var err = json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response, err := tt.TH.HandleUpdateTask(data.Id, data.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode("All went smoothly")
	log.Default().Println(response)
}

func (tt *TodoTransport) DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	var data models.Task
	var err = json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response, err := tt.TH.HandleDeleteTask(data.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode("All went smoothly")
	log.Default().Println(response)
}

func (tt *TodoTransport) GetTasksDoneFalse(w http.ResponseWriter, r *http.Request) {
	response, err := tt.TH.HandleGetHangingTasks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(response)
}

func (tt *TodoTransport) GetTasksDoneTrue(w http.ResponseWriter, r *http.Request) {
	response, err := tt.TH.HandleGetCompletedTasks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(response)
}

type authMiddleware func(next http.HandlerFunc) http.HandlerFunc

func NewTasksRoute(th *TodoTransport, AuthRequired authMiddleware) *http.ServeMux {
	var route = http.NewServeMux()

	route.HandleFunc("GET /tasks/all", AuthRequired(th.GetAllTasksHandler))
	route.HandleFunc("POST /tasks/new", AuthRequired(th.PostTaskHandler))
	route.HandleFunc("DELETE /tasks/{name}", AuthRequired(th.DeleteTaskHandler))
	route.HandleFunc("PATCH /tasks/update/{id}", AuthRequired(th.PatchTaskHandler))
	route.HandleFunc("GET /tasks/done-false", AuthRequired(th.GetTasksDoneFalse))
	route.HandleFunc("GET /tasks/done-true", AuthRequired(th.GetTasksDoneTrue))

	return route
}
