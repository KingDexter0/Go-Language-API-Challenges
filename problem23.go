package main

import (
	"net/http"
)

func ServiceMaintenanceHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusServiceUnavailable)
	w.Write([]byte("Service is temporarily unavailable due to maintenance. Please try again later."))
}
