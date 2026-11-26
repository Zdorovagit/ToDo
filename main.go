package main

import (
	"log"
	"net/http"
)

func main() {

	http.HandleFunc("/hello", WelcomeHandler)

	log.Fatal(http.ListenAndServe(":67", nil))
}
