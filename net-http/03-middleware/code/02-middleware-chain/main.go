// 02-middleware-chain shows the chain() helper in use, plus per-route-group
// middleware with the standard mux (an admin subtree gets requireAuth, the
// public subtree doesn't, and every request — including rejected ones —
// still passes through the shared logging middleware). Run with `go run .`:
//
//	curl -i http://localhost:4000/health
//	curl -i http://localhost:4000/admin/users
//	curl -i -H "Authorization: Bearer secret" http://localhost:4000/admin/users
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
)

type contextKey string

const requestIDKey contextKey = "requestID"

func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 8)
		rand.Read(b)
		id := hex.EncodeToString(b)
		ctx := context.WithValue(r.Context(), requestIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, _ := r.Context().Value(requestIDKey).(string)
		log.Printf("[%s] %s %s", id, r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok\n"))
}

func listUsers(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("admin: list of users\n"))
}

func main() {
	publicMux := http.NewServeMux()
	publicMux.HandleFunc("GET /health", healthCheck)

	adminMux := http.NewServeMux()
	adminMux.HandleFunc("GET /admin/users", listUsers)
	adminHandler := requireAuth(adminMux) // ONLY this subtree requires auth

	mux := http.NewServeMux()
	mux.Handle("/", publicMux)
	mux.Handle("/admin/", adminHandler)

	// requestID and logRequests apply globally — even to rejected /admin
	// requests, because they sit OUTSIDE requireAuth in the chain.
	globalHandler := chain(mux, requestID, logRequests)

	log.Println("starting server on :4000")
	log.Fatal(http.ListenAndServe(":4000", globalHandler))
}
