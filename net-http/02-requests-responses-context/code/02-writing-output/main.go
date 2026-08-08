// 02-writing-output demonstrates the marshal-before-WriteHeader pattern, a
// consistent JSON error envelope, and a flushed streaming response. Run
// with `go run .`:
//
//	curl -i http://localhost:4000/user/42
//	curl -i http://localhost:4000/user/999
//	curl -i http://localhost:4000/stream
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type user struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

var users = map[int]user{
	42: {ID: 42, Name: "Ada Lovelace"},
}

type errorResponse struct {
	Error string `json:"error"`
}

// writeJSON marshals data BEFORE writing the status header, so a marshal
// failure never leaves a committed status code with a broken body.
func writeJSON(w http.ResponseWriter, status int, data any) {
	js, err := json.Marshal(data)
	if err != nil {
		// Marshal failed before anything was written — safe to fall back
		// to a plain 500 here.
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(js)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func getUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	u, ok := users[42] // simplified: real code would parse+look up id
	if id != "42" || !ok {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func stream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")

	for i := 0; i < 5; i++ {
		fmt.Fprintf(w, "data: chunk %d\n\n", i)
		if ok {
			flusher.Flush()
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /user/{id}", getUser)
	mux.HandleFunc("GET /stream", stream)

	log.Println("starting server on :4000")
	log.Fatal(http.ListenAndServe(":4000", mux))
}
