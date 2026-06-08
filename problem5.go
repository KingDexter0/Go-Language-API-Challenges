package main

import (
	"fmt"
	"net/http"
)

func GetOrderHandler(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("orderID")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "%s", orderID)
}
