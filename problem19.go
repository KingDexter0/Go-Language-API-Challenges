package main

import (
	"net/http"
)

func DeleteAccountHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Account deleted"))
}

func SetupRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /accounts", DeleteAccountHandler)
	return mux
}
