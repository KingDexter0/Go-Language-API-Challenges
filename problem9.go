package main

import (
	"net/http"
)

type contextKey string

const requestIDKey contextKey = "request_id"

func ProcessTxHandler(w http.ResponseWriter, r *http.Request) {
	val := r.Context().Value(requestIDKey)
	reqID, ok := val.(string)
	if !ok {
		http.Error(w, "Internal Server Error: request_id missing or invalid", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(reqID))
}
