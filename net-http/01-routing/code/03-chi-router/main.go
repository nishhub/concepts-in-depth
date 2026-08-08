// 03-chi-router shows chi's route groups with per-group middleware — the
// main thing the standard mux doesn't give you for free (see
// 01-routing/03-third-party-routers.md). Compare r.Use inside r.Route
// against module 03's hand-rolled middleware chaining over the standard
// mux. Run with `go run .`:
//
//	curl -i http://localhost:4000/health
//	curl -i http://localhost:4000/admin/users                              # 401
//	curl -i -H "Authorization: Bearer secret" http://localhost:4000/admin/users
package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func healthCheck(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "ok")
}

func listUsers(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "admin: list of users")
}

func deleteUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id") // chi's own param accessor — NOT r.PathValue
	fmt.Fprintf(w, "admin: deleted user %s\n", id)
}

// requireAuth is a minimal middleware: it wraps the next handler and only
// calls it if the Authorization header matches. See module 03 for the
// pattern in depth — this is the same shape, just applied via r.Use
// instead of hand-composed.
func requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger) // applies to every route below

	r.Get("/health", healthCheck) // public, no auth required

	r.Route("/admin", func(r chi.Router) {
		r.Use(requireAuth) // ONLY applies inside this /admin group
		r.Get("/users", listUsers)
		r.Delete("/users/{id}", deleteUser)
	})

	log.Println("starting server on :4000")
	log.Fatal(http.ListenAndServe(":4000", r)) // chi's router IS an http.Handler
}
