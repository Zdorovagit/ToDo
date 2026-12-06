package main

import (
	"log"
	"net/http"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/Zdorovagit/ToDo/auth"
	db "github.com/Zdorovagit/ToDo/database"
	hnd "github.com/Zdorovagit/ToDo/handlers"
)

func main() {

	db := db.Connect()

	log.Println("Successful db connect")
	http.HandleFunc("GET /article", hnd.HandleGreeting)
	http.HandleFunc("GET /tasks", auth.AuthRequired(hnd.HandleGetListOfTasks))
	http.HandleFunc("POST /tasks/new", auth.AuthRequired(hnd.HandleAddTask))
	http.HandleFunc("DELETE /tasks/{id}", auth.AuthRequired(hnd.HandleRemoveTask))
	http.HandleFunc("PATCH /tasks/{id}", auth.AuthRequired(hnd.HandleUpdateTask))
	http.HandleFunc("POST /login", hnd.HandleLogging)

	log.Fatal(http.ListenAndServe("0.0.0.0:67", nil))
}
