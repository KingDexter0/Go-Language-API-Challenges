package main

import (
	"encoding/json"
	"errors"
	"net/http"
)

type Config struct {
	Count int `json:"count"`
}

func DecodeConfigHandler(w http.ResponseWriter, r *http.Request) {
	var cfg Config
	err := json.NewDecoder(r.Body).Decode(&cfg)
	if err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			http.Error(w, "Bad Request: data type mismatch for field "+typeErr.Field, http.StatusBadRequest)
			return
		}
		http.Error(w, "Bad Request: "+err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
}
