package main

import (
	"log"
	"net/http"
)

func main() {

	http.HandleFunc("/", WelcomeHandler)
	http.HandleFunc("GET /tasks", handleGetLists)
	http.HandleFunc("POST /tasks/new", handleAddingLists)
	log.Fatal(http.ListenAndServe(":67", nil))
}
