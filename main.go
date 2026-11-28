package main

import (
	"log"
	"net/http"
)

func main() {

	http.HandleFunc("/", WelcomeHandler)
	http.HandleFunc("GET /tasks", handleGetListOfTasks)
	http.HandleFunc("POST /tasks/new", handleAddTask)
	http.HandleFunc("DELETE /tasks/{id}", handleRemoveTask)
	log.Fatal(http.ListenAndServe(":67", nil))
}
