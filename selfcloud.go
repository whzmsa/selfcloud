package main

import (
	"fmt"
	"net/http"

	"whzmsa.me/selfcloud/notes"
	"whzmsa.me/selfcloud/users"
)

func main() {
	mux := http.NewServeMux()

	mux.Handle("/notes/", http.StripPrefix("/notes", notes.Handler()))
	mux.Handle("/users/", http.StripPrefix("/users", users.Handler()))

	// later root routes here e.g.
	// mux.HandleFunc("GET /{s}", ...)

	fmt.Println("selfcloud running on :8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		fmt.Println("Error starting server:", err)
	}
}
