package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type todoItem struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
	Done bool   `json:"isdone"`
}

type change struct {
	Name string `json:"name"`
	Done bool   `json:"isdone"`
}

var dbSimulation = make([]todoItem, 0)

func WelcomeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, this is to do list, use terminal to operate:\n")
	fmt.Fprintf(w, `
	GET lsit: /lists
	Add new list: /lists/new
	Delete specific list: /delete/list/id
	`)
}

func handleGetListOfTasks(w http.ResponseWriter, r *http.Request) {
	if len(dbSimulation) == 0 {
		fmt.Fprint(w, "Nothing to list")
		return
	}

	for _, task := range dbSimulation {
		fmt.Fprintf(w, "%d\n%s\n%v\n", task.Id, task.Name, task.Done)
	}
}

func handleAddTask(w http.ResponseWriter, r *http.Request) {
	var data todoItem
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	dbSimulation = append(dbSimulation, data)
}

func handleRemoveTask(w http.ResponseWriter, r *http.Request) {
	var data, err = strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
	}

	for index, task := range dbSimulation {
		if task.Id == data {
			dbSimulation = append(dbSimulation[:index], dbSimulation[index+1:]...)
		}
	}
}

func handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	var desiredItem, err = strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	var data change
	err = json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	for i := range dbSimulation {
		if dbSimulation[i].Id == desiredItem {
			dbSimulation[i].Name = data.Name
			dbSimulation[i].Done = data.Done
			return
		}
	}

	http.Error(w, "Task not found", http.StatusNotFound)
}
