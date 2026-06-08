package main

import (
	"log"
	"net/http"
)

func ExecutionTimer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		log.Println("Request finalized")
	})
}
