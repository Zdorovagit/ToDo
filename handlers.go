package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type TodoItem struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
	Done bool   `json:"isdone"`
}

var dbSimulation = make([]TodoItem, 0)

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

	for _, task := range dbSimulation {
		fmt.Fprintf(w, "%d\n%s\n%v", task.Id, task.Name, task.Done)
	}
}

func handleAddingLists(w http.ResponseWriter, r *http.Request) {
	var data TodoItem
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	dbSimulation = append(dbSimulation, data)
}
