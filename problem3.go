package main

import (
	"encoding/json"
	"net/http"
)

func ListUsersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	users := []string{"alice", "bob", "charlie"}
	_ = json.NewEncoder(w).Encode(users)
}
