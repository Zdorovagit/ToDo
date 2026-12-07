package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Zdorovagit/ToDo/auth"
)

var dbSimulation = make([]todoItem, 0)

func HandleGreeting(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, this is to do list, use terminal to operate:\n")
}

func HandleGetListOfTasks(w http.ResponseWriter, r *http.Request) {

	// rows, err := db.Query()
	w.Header().Set("Content-Type", "application/json")

	if len(dbSimulation) == 0 {
		json.NewEncoder(w).Encode([]todoItem{})
		return
	}

	for _, task := range dbSimulation {
		fmt.Fprintf(w, "%d\n%s\n%v\n", task.Id, task.Name, task.Done)
	}
}

func HandleAddTask(w http.ResponseWriter, r *http.Request) {
	var data todoItem
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	dbSimulation = append(dbSimulation, data)
}

func HandleRemoveTask(w http.ResponseWriter, r *http.Request) {
	var data, err = strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	for index, task := range dbSimulation {
		if task.Id == data {
			dbSimulation = append(dbSimulation[:index], dbSimulation[index+1:]...)
			return
		}
	}
}

func HandleUpdateTask(w http.ResponseWriter, r *http.Request) {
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

func HandleLogging(w http.ResponseWriter, r *http.Request) {
	var user User

	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if _, ok := Users[user.UserName]; !ok {
		Users[user.UserName] = user.Password
		fmt.Fprint(w, "registered user "+user.UserName)
		token, err := auth.Creation(user.UserName)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		err = json.NewEncoder(w).Encode(&token)
		return
	}

	token, err := auth.Creation(user.UserName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = json.NewEncoder(w).Encode(&token)

	fmt.Fprint(w, "Already has an account")
}
