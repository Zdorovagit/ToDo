package main

import (
	"log"
	"net/http"

	_ "github.com/jackc/pgx/v5/stdlib"

	auth "github.com/Zdorovagit/ToDo/internal/auth"
	repo "github.com/Zdorovagit/ToDo/internal/repository"
	todoSVC "github.com/Zdorovagit/ToDo/internal/todo/todo-service"
	todoRoute "github.com/Zdorovagit/ToDo/internal/todo/todo-transport"
	userSVC "github.com/Zdorovagit/ToDo/internal/user/user-service"
)

func main() {
	var db, err = repo.Connect()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Successful db connect")

	var repositorEntry = repo.NewRepo(db)

	var (
		todoHandle = todoSVC.TodoService{Repo: repositorEntry}
		todoRoute  = todoRoute.NewTasksRoute(&todoRoute.TodoTransport{TH: &todoHandle},
			auth.AuthRequired)
	)

	var (
		userHandler = userSVC.UserService{Repo: repositorEntry, TokenGen: auth.TokenGenerator}
		// userRoute = userRoute.
	)

	rootMux := http.NewServeMux()
	rootMux.Handle("/tasks", todoRoute)

	log.Fatal(http.ListenAndServe("0.0.0.0:67", todoRoute))
}
