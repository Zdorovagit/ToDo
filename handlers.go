package main

import (
	"fmt"
	"html"
	"net/http"
)

var dbSimulation = make([]string, 0)

func WelcomeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, %q", html.EscapeString(r.URL.Path))
}
