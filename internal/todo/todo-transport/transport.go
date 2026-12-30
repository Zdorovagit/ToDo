package todo

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"github.com/Zdorovagit/ToDo/internal/models"
)

type TodoHadler interface {
	HadleGetAllTasks(name string) ([]models.Task, error)
	HandlePostTask(id int, user_name, name string) (sql.Result, error)
	HandleUpdateTask(name, newName, userName string) (sql.Result, error)
	HandleDeleteTask(name, userName string) (sql.Result, error)
	HandleGetHangingTasks(userName string) ([]models.Task, error)
	HandleGetCompletedTasks(userName string) ([]models.Task, error)
}

type taskpp struct {
	models.Task
	UserName string `json:"user-name"`
}

type TodoTransport struct {
	TH TodoHadler
}

func (tt *TodoTransport) GetAllTasksHandler(w http.ResponseWriter, r *http.Request) {
	var claims = r.Context().Value(models.ConetextClaims{CtxClaims: "claims"}).(*models.Claims)

	taskList, err := tt.TH.HadleGetAllTasks(claims.UserName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(taskList)
}

func (tt *TodoTransport) PostTaskHandler(w http.ResponseWriter, r *http.Request) {
	var data taskpp
	var err = json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var claims = r.Context().Value(models.ConetextClaims{CtxClaims: "claims"}).(*models.Claims)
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

	response, err := tt.TH.HandleUpdateTask(data.Name, data.NewName, data.UserName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode("All went smoothly")
	log.Default().Println(response)
}

func (tt *TodoTransport) DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	var data taskpp
	var claims = r.Context().Value(models.ConetextClaims{CtxClaims: "claims"}).(*models.Claims)
	data.UserName = claims.UserName
	var err = json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response, err := tt.TH.HandleDeleteTask(data.Name, data.UserName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode("All went smoothly")
	log.Default().Println(response)
}

func (tt *TodoTransport) GetTasksDoneFalse(w http.ResponseWriter, r *http.Request) {
	var claims = r.Context().Value(models.ConetextClaims{CtxClaims: "claims"}).(*models.Claims)
	response, err := tt.TH.HandleGetHangingTasks(claims.UserName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(response)
}

func (tt *TodoTransport) GetTasksDoneTrue(w http.ResponseWriter, r *http.Request) {
	var claims = r.Context().Value(models.ConetextClaims{CtxClaims: "claims"}).(*models.Claims)
	response, err := tt.TH.HandleGetCompletedTasks(claims.UserName)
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
	route.HandleFunc("DELETE /tasks/delete", AuthRequired(th.DeleteTaskHandler))
	route.HandleFunc("PATCH /tasks/update-name", AuthRequired(th.PatchTaskHandler))
	route.HandleFunc("GET /tasks/done-false", AuthRequired(th.GetTasksDoneFalse))
	route.HandleFunc("GET /tasks/done-true", AuthRequired(th.GetTasksDoneTrue))

	return route
}
