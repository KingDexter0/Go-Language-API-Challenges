package main

import (
	"net/http"
)

func ClientAgentHandler(w http.ResponseWriter, r *http.Request) {
	userAgent := r.Header.Get("User-Agent")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(userAgent))
}
