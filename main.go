package main

import (
	"log"
	"net/http"
)

func main() {

	http.HandleFunc("/", WelcomeHandler)

	log.Fatal(http.ListenAndServe(":67", nil))
}
