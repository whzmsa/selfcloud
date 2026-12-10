package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Note struct {
	Id         int    `json:"id"`
	Name       string `json:"note"`
	Content    string `json:"content"`
	ModifiedAt int64  `json:"modified_at"` // unix timestamps
	CreatedAt  int64  `json:"created_at"`  // ^^^
}

type Folder struct {
	Id         int    `json:"id"`
	Name       string `json:"name"`
	Location   int    `json:"location"`
	Notes      []Note `json:"notes"`
	ModifiedAt int64  `json:"modified_at"` // unix timestamps
	CreatedAt  int64  `json:"created_at"`  // ^^^
}

type User struct {
	Name string `json:"name"`
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	response := Note{
		Name:       "This is the note!!",
		Content:    "I've written this into my note!",
		ModifiedAt: 1,
		CreatedAt:  1,
	}

	json.NewEncoder(w).Encode(response)
}

func userHandler(w http.ResponseWriter, r *http.Request) {
	var user User

	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	fmt.Fprintf(w, "Hello, %s!\n", user.Name)
}

func setupHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "setup page")
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/user", userHandler)
	http.HandleFunc("/setup", setupHandler)

	fmt.Println("Server running on :8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
