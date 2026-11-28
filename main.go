package main

import (
	"log"
	"net/http"
)

func main() {

	http.HandleFunc("GET /article", WelcomeHandler)
	http.HandleFunc("GET /tasks", handleGetListOfTasks)
	http.HandleFunc("POST /tasks/new", handleAddTask)
	http.HandleFunc("DELETE /tasks/{id}", handleRemoveTask)
	http.HandleFunc("PATCH /tasks/{id}", handleUpdateTask)

	log.Fatal(http.ListenAndServe(":67", nil))
}
