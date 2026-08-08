// 01-enhanced-servemux demonstrates Go 1.22+ ServeMux: method-prefixed
// patterns, {id} wildcards, {path...} trailing wildcards, automatic 405s,
// and precedence between a wildcard route and a more specific literal
// route. Run with `go run .`:
//
//	curl -i -X GET  "http://localhost:4000/users/42"
//	curl -i -X GET  "http://localhost:4000/users/me"
//	curl -i -X POST "http://localhost:4000/users/42"   # 405, check Allow header
//	curl -i -X GET  "http://localhost:4000/files/a/b/c.txt"
//	curl -i -X GET  "http://localhost:4000/"
//	curl -i -X GET  "http://localhost:4000/nope"
package main

import (
	"fmt"
	"log"
	"net/http"
)

func getUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	fmt.Fprintf(w, "getUser: id=%q\n", id)
}

func getCurrentUser(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "getCurrentUser: this is the literal /users/me route, not {id}")
}

func serveFiles(w http.ResponseWriter, r *http.Request) {
	path := r.PathValue("path")
	fmt.Fprintf(w, "serveFiles: requested path=%q\n", path)
}

func home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "home (catch-all subtree \"/\")")
}

func main() {
	mux := http.NewServeMux()

	// Registered in this order on purpose: /users/me is more specific than
	// /users/{id} and wins for that exact path regardless of which was
	// registered first. Try swapping the two Register calls below — the
	// behavior for "GET /users/me" does not change.
	mux.HandleFunc("GET /users/{id}", getUser)
	mux.HandleFunc("GET /users/me", getCurrentUser)

	mux.HandleFunc("GET /files/{path...}", serveFiles)

	// Note: "GET /" here, not the bare "/". A bare "/" has no method
	// restriction, so it would match ANY method as a fallback and you'd
	// never see a 405 from this mux again — see the "Automatic 405s only
	// happen if nothing else matches" note in 01-enhanced-servemux.md.
	mux.HandleFunc("GET /", home)

	log.Println("starting server on :4000")
	log.Fatal(http.ListenAndServe(":4000", mux))
}
