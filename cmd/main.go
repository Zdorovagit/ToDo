package main

import (
	"log"
	"net/http"
)

func main() {

	http.HandleFunc("GET /article", HandleGreeting)
	http.HandleFunc("GET /tasks", HandleGetListOfTasks)
	http.HandleFunc("POST /tasks/new", HandleAddTask)
	http.HandleFunc("DELETE /tasks/{id}", HandleRemoveTask)
	http.HandleFunc("PATCH /tasks/{id}", HandleUpdateTask)

	log.Fatal(http.ListenAndServe("0.0.0.0:67", nil))
}
