package main

import "net/http"

// middleware is the shape every wrapper in this example follows:
// take a Handler, return a new Handler wrapping it.
type middleware func(http.Handler) http.Handler

// chain applies mws to h so that request flow goes mws[0] -> mws[1] -> ...
// -> h, and the response unwinds back through mws in reverse. To achieve
// that, we must apply the LAST middleware first (wrap h with it, making it
// innermost) and the FIRST middleware last (wrap everything else with it,
// making it outermost) — hence iterating the slice backwards.
func chain(h http.Handler, mws ...middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}
