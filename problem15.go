package main

import (
	"io"
	"net/http"
)

func DocumentUploadHandler(w http.ResponseWriter, r *http.Request) {
	file, _, err := r.FormFile("invoice")
	if err != nil {
		http.Error(w, "Bad Request: missing invoice file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Internal Server Error: failed to read file", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(string(fileBytes)))
}
