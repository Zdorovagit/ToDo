package main

import (
	"log"
	"net/http"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/Zdorovagit/ToDo/auth"
	hnd "github.com/Zdorovagit/ToDo/handlers"
	repo "github.com/Zdorovagit/ToDo/internal/todo/todo-repository"
	todo "github.com/Zdorovagit/ToDo/internal/todo/todo-service"
	route "github.com/Zdorovagit/ToDo/internal/todo/todo-transport"
)

func main() {
	var db, err = repo.Connect()
	if err != nil {
		log.Fatal(err)
	}

	var todoHandle = todo.TodoService{Repo: repo.NewRepo(db)}

	var todoRoute = route.NewRoute(&route.TodoTransport{TH: &todoHandle})

	var mux = http.NewServeMux()

	log.Println("Successful db connect")
	mux.HandleFunc("GET /article", hnd.HandleGreeting)
	mux.HandleFunc("GET /tasks", auth.AuthRequired(hnd.HandleGetListOfTasks))
	mux.HandleFunc("POST /tasks/new", auth.AuthRequired(hnd.HandleAddTask))
	mux.HandleFunc("DELETE /tasks/{id}", auth.AuthRequired(hnd.HandleRemoveTask))
	mux.HandleFunc("PATCH /tasks/{id}", auth.AuthRequired(hnd.HandleUpdateTask))
	mux.HandleFunc("POST /login", hnd.HandleLogging)

	log.Fatal(http.ListenAndServe("0.0.0.0:67", todoRoute))
}
