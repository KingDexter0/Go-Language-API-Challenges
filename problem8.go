package main

import (
	"context"
	"net/http"
)

type contextKey string

const requestIDKey contextKey = "request_id"

func WithRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), requestIDKey, "tx-9999")
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
