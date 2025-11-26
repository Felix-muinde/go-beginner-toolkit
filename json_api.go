package main

import (
	"encoding/json"
	"net/http"
)

type Message struct {
	Success bool   `json:"success"`
	Note    string `json:"note"`
}

func jsonHandler(w http.ResponseWriter, r *http.Request) {
	response := Message{
		Success: true,
		Note:    "This is a JSON response from Go!",
	}

	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/json", jsonHandler)
	http.ListenAndServe(":8080", nil)
}
