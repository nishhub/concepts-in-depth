// 02-wildcards-and-safety shows a {path...} trailing wildcard used safely
// (cleaned and confined to a root directory) versus what would happen if
// you trusted it blindly, with the unsafe path commented out and explained
// rather than left runnable. Run with `go run .`:
//
//	curl -i "http://localhost:4000/files/a/b/c.txt"
//	curl -i "http://localhost:4000/files/../../etc/passwd"
//	curl -i "http://localhost:4000/orgs/anthropic/repos/claude-code"
package main

import (
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"strings"
)

const uploadsRoot = "./uploads" // pretend this is where user files live

func serveFilesSafely(w http.ResponseWriter, r *http.Request) {
	requested := r.PathValue("path") // attacker-controlled — may contain "../"

	// filepath.Clean collapses "../" segments; joining onto uploadsRoot
	// AFTER cleaning, then verifying the result still starts with
	// uploadsRoot, is what actually prevents escaping the directory.
	// (http.FileServer / http.ServeFile do an equivalent check for you —
	// this is here so you see what "an equivalent check" means concretely.)
	cleaned := filepath.Clean("/" + requested) // leading "/" forces Clean to
	fullPath := filepath.Join(uploadsRoot, cleaned) // resolve from a fixed root

	if !strings.HasPrefix(fullPath, filepath.Clean(uploadsRoot)+string(filepath.Separator)) {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	fmt.Fprintf(w, "requested: %q\ncleaned:   %q\nresolved:  %q  (would be opened under %s)\n",
		requested, cleaned, fullPath, uploadsRoot)

	// UNSAFE version, for comparison — never do this:
	//   os.Open(filepath.Join(uploadsRoot, requested))
	// With requested = "../../etc/passwd", filepath.Join happily collapses
	// the ".." segments against uploadsRoot and can walk right out of it,
	// because Join does not know uploadsRoot is meant to be a boundary.
}

func orgRepo(w http.ResponseWriter, r *http.Request) {
	org := r.PathValue("org")
	repo := r.PathValue("repo")
	fmt.Fprintf(w, "org=%q repo=%q\n", org, repo)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /files/{path...}", serveFilesSafely)
	mux.HandleFunc("GET /orgs/{org}/repos/{repo}", orgRepo)

	log.Println("starting server on :4000")
	log.Fatal(http.ListenAndServe(":4000", mux))
}
