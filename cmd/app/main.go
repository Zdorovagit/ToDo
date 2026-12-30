package main

import (
	"log"
	"net/http"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/rs/cors"

	auth "github.com/Zdorovagit/ToDo/internal/auth"
	repo "github.com/Zdorovagit/ToDo/internal/repository"
	todoSVC "github.com/Zdorovagit/ToDo/internal/todo/todo-service"
	todoRoute "github.com/Zdorovagit/ToDo/internal/todo/todo-transport"
	userSVC "github.com/Zdorovagit/ToDo/internal/users/user-service"
	userRoute "github.com/Zdorovagit/ToDo/internal/users/user-transport"
)

func main() {
	var db, err = repo.Connect()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Successful db connect")

	var repository = repo.NewRepo(db)

	var (
		todoHandle = todoSVC.TodoService{Repo: repository}
		todoRoute  = todoRoute.NewTasksRoute(&todoRoute.TodoTransport{TH: &todoHandle},
			auth.AuthRequired)
	)

	var (
		userHandler = userSVC.UserService{Repo: repository, TokenGen: auth.TokenGenerator}
		userRoute   = userRoute.NewUserRoute(&userRoute.UserTransport{UH: &userHandler})
	)

	c := NewCors()

	rootMux := http.NewServeMux()
	rootMux.Handle("/tasks/", c.Handler(todoRoute))
	rootMux.Handle("/users/", c.Handler(userRoute))

	server := NewServer(rootMux)

	log.Fatal(server.ListenAndServe())
}

func NewCors() *cors.Cors {
	return cors.New(cors.Options{
		AllowedHeaders: []string{"Authorization, Content-Type: application/json"},
		AllowedOrigins: []string{"localhost:67"},
		AllowedMethods: []string{"GET", "POST", "DELETE"},
	})
}

func NewServer(handler http.Handler) *http.Server {
	return &http.Server{
		Addr:         "localhost:67",
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}
}
