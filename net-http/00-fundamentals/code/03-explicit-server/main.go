// 03-explicit-server contrasts the tutorial-style package-level
// http.HandleFunc/http.ListenAndServe(nil) against the production pattern:
// your own ServeMux and a fully-configured http.Server. The package-level
// call is left in, commented, purely so you can read exactly what it would
// have registered and where (the global http.DefaultServeMux) — never
// uncomment this in real code, see 00-fundamentals/03-server-and-listenandserve.md.
//
// Run with `go run .`, then:
//
//	curl -i http://localhost:4000/
//	curl -i http://localhost:4000/healthz
package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "home")
}

func healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "ok")
}

func main() {
	// --- What you should NOT do in production code ---
	// http.HandleFunc("/", home)          // registers on the GLOBAL http.DefaultServeMux
	// log.Fatal(http.ListenAndServe(":4000", nil)) // nil Handler => falls back to DefaultServeMux
	//
	// Any imported package that also calls http.HandleFunc (e.g. importing
	// net/http/pprof for its side effects) silently adds routes to that
	// same global mux — routes you never explicitly wired up.

	// --- The pattern to actually use ---
	mux := http.NewServeMux()
	mux.HandleFunc("/", home)
	mux.HandleFunc("/healthz", healthz)

	server := &http.Server{
		Addr:         ":4000",
		Handler:      mux,
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Println("starting server on", server.Addr)
	log.Fatal(server.ListenAndServe())
}
