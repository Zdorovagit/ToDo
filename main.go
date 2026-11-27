package main

import (
	"log"
	"net/http"
)

func main() {

	http.HandleFunc("/", WelcomeHandler)
	http.HandleFunc("GET /lists", handleGetLists)
	http.HandleFunc("POST /lists/new", handleAddingLists)
	log.Fatal(http.ListenAndServe(":67", nil))
}
