// 01-hello-world demonstrates the absolute minimum net/http server:
// a ServeMux you construct yourself, two HandlerFunc routes, and an
// explicit http.Server. Run with `go run .`, then in another terminal:
//
//	curl -i http://localhost:4000/
//	curl -i http://localhost:4000/hello
//	curl -i http://localhost:4000/nope   (404 from the mux, not from us)
package main

import (
	"fmt"
	"log"
	"net/http"
)

func home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to the home page.")
}

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, from /hello!")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", home)
	mux.HandleFunc("/hello", hello)

	log.Println("starting server on :4000")
	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err) // ListenAndServe only returns on error, so Fatal is correct here
}
