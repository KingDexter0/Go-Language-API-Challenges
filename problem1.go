package main

import (
	"encoding/json"
	"net/http"
)

type Product struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

func CreateProductHandler(w http.ResponseWriter, r *http.Request) {
	var prod Product
	err := json.NewDecoder(r.Body).Decode(&prod)
	if err != nil {
		http.Error(w, "Bad Request: unparseable JSON payload", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Product created successfully"))
}
