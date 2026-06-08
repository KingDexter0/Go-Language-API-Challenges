package main

import (
	"fmt"
	"net/http"
)

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	limit := r.URL.Query().Get("limit")
	if limit == "" {
		limit = "20"
	}
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "%s", limit)
}
