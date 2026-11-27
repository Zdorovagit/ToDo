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

func handleGetLists(w http.ResponseWriter, r *http.Request) {
	if len(dbSimulation) == 0 {
		fmt.Fprint(w, "Nothing to list")
		return
	}
	fmt.Fprintf(w, "%v", dbSimulation)
}

func handleAddingLists(w http.ResponseWriter, r *http.Request) {
	dbSimulation = append(dbSimulation, "new list")
}
