package main

import (
	"net/http"
	"time"
)

func main() {
	mux := http.NewServeMux()
	server := &http.Server{
		Addr:        ":9000",
		Handler:     mux,
		ReadTimeout: 3 * time.Second,
	}
	_ = server.ListenAndServe()
}
