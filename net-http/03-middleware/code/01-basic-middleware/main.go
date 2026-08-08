// 01-basic-middleware shows the minimal middleware shape plus a
// ResponseWriter wrapper that captures the status code for logging. Run
// with `go run .` and watch stdout while curling:
//
//	curl -i http://localhost:4000/
//	curl -i http://localhost:4000/missing
package main

import (
	"log"
	"net/http"
	"time"
)

// statusRecorder wraps http.ResponseWriter to capture the status code
// written by the handler nested inside it. Write/Header are inherited via
// embedding; only WriteHeader is overridden.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		start := time.Now()

		next.ServeHTTP(rec, r) // pass the WRAPPER down, not the original w

		log.Printf("%s %s %d %s", r.Method, r.URL.Path, rec.status, time.Since(start))
	})
}

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("home\n"))
}

func main() {
	mux := http.NewServeMux()
	// "GET /{$}" matches ONLY the exact root path. A bare "/" would be a
	// catch-all subtree matching every unmatched path (module 01) — with
	// that, "/missing" would silently hit home() with a 200 instead of
	// ever reaching the mux's built-in 404, and this example would have
	// nothing interesting to log.
	mux.HandleFunc("GET /{$}", home)

	handler := logRequests(mux)

	log.Println("starting server on :4000")
	log.Fatal(http.ListenAndServe(":4000", handler))
}
