// 02-custom-handler-type shows three ways to satisfy http.Handler side by
// side, so the interface stops feeling like magic:
//
//  1. countHandler:  a struct with a ServeHTTP method — the raw interface,
//     no adapter involved. Holds state (a request counter) directly.
//  2. greet:          a plain function, adapted via http.HandlerFunc.
//  3. application:    the pattern real production code uses — a struct
//     holding dependencies (here, just a logger) whose *methods* are
//     handlers, registered with mux.HandleFunc(pattern, app.methodName).
//
// Run with `go run .`, then:
//
//	curl -i http://localhost:4000/count
//	curl -i http://localhost:4000/count
//	curl -i http://localhost:4000/greet
//	curl -i http://localhost:4000/whoami
package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"sync/atomic"
)

// countHandler implements http.Handler directly (no HandlerFunc involved).
// It embeds state — an atomic counter — showing that a Handler can be any
// type, not just a wrapped function.
type countHandler struct {
	n atomic.Int64
}

func (h *countHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	count := h.n.Add(1)
	fmt.Fprintf(w, "this handler has been hit %d time(s)\n", count)
}

// greet is a plain function matching the http.HandlerFunc signature. It
// gets adapted below with http.HandlerFunc(greet).
func greet(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "hello!")
}

// application holds shared dependencies. In real code this is *sql.DB, a
// template cache, config, etc. — see module 08 for the full pattern. Every
// handler method has access to everything on app without touching a global.
type application struct {
	logger *slog.Logger
}

func (app *application) whoami(w http.ResponseWriter, r *http.Request) {
	app.logger.Info("whoami called", "remote_addr", r.RemoteAddr)
	fmt.Fprintf(w, "you are %s\n", r.RemoteAddr)
}

func main() {
	mux := http.NewServeMux()

	// 1. Register the struct's ServeHTTP method directly — countHandler
	//    itself satisfies http.Handler, so mux.Handle (not HandleFunc)
	//    takes it as-is.
	mux.Handle("/count", &countHandler{})

	// 2. Explicit cast to HandlerFunc, spelled out so you see the
	//    mechanism HandleFunc normally hides from you.
	mux.Handle("/greet", http.HandlerFunc(greet))

	// 3. The production pattern: a method value app.whoami already has
	//    signature func(http.ResponseWriter, *http.Request), so it plugs
	//    straight into HandleFunc.
	app := &application{logger: slog.Default()}
	mux.HandleFunc("/whoami", app.whoami)

	log.Println("starting server on :4000")
	log.Fatal(http.ListenAndServe(":4000", mux))
}
