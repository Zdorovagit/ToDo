package main

import (
	"log"
	"net/http"

	"github.com/Zdorovagit/ToDo/handlers"
)

func main() {

	http.HandleFunc("GET /article", handlers.HandleGreeting)
	http.HandleFunc("GET /tasks", handlers.HandleGetListOfTasks)
	http.HandleFunc("POST /tasks/new", handlers.HandleAddTask)
	http.HandleFunc("DELETE /tasks/{id}", handlers.HandleRemoveTask)
	http.HandleFunc("PATCH /tasks/{id}", handlers.HandleUpdateTask)

	log.Fatal(http.ListenAndServe("0.0.0.0:67", nil))
}
