package main

import (
	"log"
	"net/http"

	hnd "github.com/Zdorovagit/ToDo/handlers"
)

func main() {

	hnd.Users["admin"] = "gaylord"

	http.HandleFunc("GET /article", hnd.HandleGreeting)
	http.HandleFunc("GET /tasks", hnd.HandleGetListOfTasks)
	http.HandleFunc("POST /tasks/new", hnd.HandleAddTask)
	http.HandleFunc("DELETE /tasks/{id}", hnd.HandleRemoveTask)
	http.HandleFunc("PATCH /tasks/{id}", hnd.HandleUpdateTask)
	http.HandleFunc("POST /login", hnd.HandleLogging)

	log.Fatal(http.ListenAndServe("0.0.0.0:67", nil))
}
