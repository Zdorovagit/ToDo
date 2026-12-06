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
	mux := http.NewServeMux()
	db, err := db.Connect()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Println("Successful db connect")
	mux.HandleFunc("GET /article", hnd.HandleGreeting)
	mux.HandleFunc("GET /tasks", auth.AuthRequired(hnd.HandleGetListOfTasks))
	mux.HandleFunc("POST /tasks/new", auth.AuthRequired(hnd.HandleAddTask))
	mux.HandleFunc("DELETE /tasks/{id}", auth.AuthRequired(hnd.HandleRemoveTask))
	mux.HandleFunc("PATCH /tasks/{id}", auth.AuthRequired(hnd.HandleUpdateTask))
	mux.HandleFunc("POST /login", hnd.HandleLogging)

	log.Fatal(http.ListenAndServe("0.0.0.0:67", mux))
}
