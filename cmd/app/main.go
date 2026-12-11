package main

import (
	"log"
	"net/http"

	_ "github.com/jackc/pgx/v5/stdlib"

	auth "github.com/Zdorovagit/ToDo/internal/auth"
	repo "github.com/Zdorovagit/ToDo/internal/repository"
	todo_service "github.com/Zdorovagit/ToDo/internal/todo/todo-service"
	todo_route "github.com/Zdorovagit/ToDo/internal/todo/todo-transport"
)

func main() {
	var db, err = repo.Connect()
	if err != nil {
		log.Fatal(err)
	}

	var todoHandle = todo_service.TodoService{Repo: repo.NewRepo(db)}
	var todoRoute = todo_route.NewRoute(&todo_route.TodoTransport{TH: &todoHandle},
		auth.AuthRequired)

	log.Println("Successful db connect")
	log.Fatal(http.ListenAndServe("0.0.0.0:67", todoRoute))
}
