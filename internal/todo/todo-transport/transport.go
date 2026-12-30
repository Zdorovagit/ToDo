package todo

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/Zdorovagit/ToDo/internal/models"
)

type TodoHandler interface {
	GetAllTasks(name string) ([]models.Task, error)
	PostTask(id int, user_name, name string) (string, error)
	DeleteTask(name, userName string) (string, error)
	UpdateTaskName(name, newName, userName string) (string, error)
	UpdateTaskDone(name, userName string, isdone bool) (string, error)
	GetUndoneTasks(userName string) ([]models.Task, error)
	GetDoneTasks(userName string) ([]models.Task, error)
}

type taskpp struct {
	models.Task
	UserName string `json:"user-name"`
}

type TodoTransport struct {
	TH TodoHandler
}

func (tt *TodoTransport) HanleGetAllTasks(w http.ResponseWriter, r *http.Request) {
	var claims = r.Context().Value(models.ConetextClaims{CtxClaims: "claims"}).(*models.Claims)

	taskList, err := tt.TH.GetAllTasks(claims.UserName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(taskList)
}

func (tt *TodoTransport) HandlePostTask(w http.ResponseWriter, r *http.Request) {
	var data taskpp
	var err = json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var claims = r.Context().Value(models.ConetextClaims{CtxClaims: "claims"}).(*models.Claims)
	data.UserName = claims.UserName

	response, err := tt.TH.PostTask(data.Id, data.UserName, data.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(response)
	log.Println("All went smoothly")
}

func (tt *TodoTransport) HandleDeleteTasks(w http.ResponseWriter, r *http.Request) {
	var data taskpp
	var claims = r.Context().Value(models.ConetextClaims{CtxClaims: "claims"}).(*models.Claims)
	data.UserName = claims.UserName
	var err = json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response, err := tt.TH.DeleteTask(data.Name, data.UserName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(response)
	log.Default().Println("All went smoothly")
}

func (tt *TodoTransport) HandleUpdateTaskName(w http.ResponseWriter, r *http.Request) {
	type taskSharp struct {
		taskpp
		NewName string `json:"new-task-name"`
	}
	var data taskSharp
	var err = json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var claims = r.Context().Value(models.ConetextClaims{CtxClaims: "claims"}).(*models.Claims)
	data.UserName = claims.UserName

	response, err := tt.TH.UpdateTaskName(data.Name, data.NewName, data.UserName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(response)
	log.Default().Println("All went smoothly")
}

func (tt *TodoTransport) HandleUpdateTaskDone(w http.ResponseWriter, r *http.Request) {
	var data taskpp
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var claims = r.Context().Value(models.ConetextClaims{CtxClaims: "claims"}).(*models.Claims)
	data.UserName = claims.UserName

	response, err := tt.TH.UpdateTaskDone(data.Name, data.UserName, data.Done)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(response)
	log.Default().Println("All went smoothly")
}

func (tt *TodoTransport) HandleGetTasksUndone(w http.ResponseWriter, r *http.Request) {
	var claims = r.Context().Value(models.ConetextClaims{CtxClaims: "claims"}).(*models.Claims)
	response, err := tt.TH.GetUndoneTasks(claims.UserName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(response)
}

func (tt *TodoTransport) HandleGetTasksDone(w http.ResponseWriter, r *http.Request) {
	var claims = r.Context().Value(models.ConetextClaims{CtxClaims: "claims"}).(*models.Claims)
	response, err := tt.TH.GetDoneTasks(claims.UserName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(response)
}

type authMiddleware func(next http.HandlerFunc) http.HandlerFunc

func NewTasksRoute(th *TodoTransport, AuthRequired authMiddleware) *http.ServeMux {
	var route = http.NewServeMux()

	route.HandleFunc("GET /tasks/all", AuthRequired(th.HanleGetAllTasks))
	route.HandleFunc("POST /tasks/new", AuthRequired(th.HandlePostTask))
	route.HandleFunc("DELETE /tasks/delete", AuthRequired(th.HandleDeleteTasks))
	route.HandleFunc("PATCH /tasks/update-name", AuthRequired(th.HandleUpdateTaskName))
	route.HandleFunc("PATCH /tasks/set-done", AuthRequired(th.HandleUpdateTaskDone))
	route.HandleFunc("GET /tasks/done-false", AuthRequired(th.HandleGetTasksUndone))
	route.HandleFunc("GET /tasks/done-true", AuthRequired(th.HandleGetTasksDone))

	return route
}
