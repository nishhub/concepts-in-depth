package main

import "net/http"

// routes builds the full handler: mux + middleware chain. Kept separate
// from main() so route growth (module by module) doesn't clutter startup
// logic, and so it's testable on its own (module 07).
func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", app.home)
	mux.HandleFunc("GET /healthz", app.healthz)

	return chain(mux,
		app.requestID,
		app.logRequests,
		app.recoverPanic,
		secureHeaders,
	)
}
