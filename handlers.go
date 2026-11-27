package main

import (
	"fmt"
	"net/http"
)

var dbSimulation = make([]string, 0)

func WelcomeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, this is to do list, use terminal to operate:\n")
	fmt.Fprintf(w, `
	GET lsit: /lists
	Add new list: /lists/new
	Delete specific list: /delete/list/id
	`)
}
