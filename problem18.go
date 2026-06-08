package main

import (
	"encoding/json"
	"net/http"
)

type ValidationPayload struct {
	Username string `json:"username"`
}

func UserValidationHandler(w http.ResponseWriter, r *http.Request) {
	var payload ValidationPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Bad Request: unparseable payload", http.StatusBadRequest)
		return
	}

	if payload.Username == "" {
		http.Error(w, "Bad Request: username must not be empty", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Validation passed"))
}
