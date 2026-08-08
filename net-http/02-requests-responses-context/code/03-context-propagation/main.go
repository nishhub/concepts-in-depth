// 03-context-propagation shows request-scoped context.Value (a request ID
// read three call-layers deep) and cancellation propagation (a "slow"
// handler that stops early and logs when the client disconnects, instead
// of running to completion pointlessly). Run with `go run .`:
//
//	curl -i http://localhost:4000/request-id
//	curl -i http://localhost:4000/slow                       # let it finish, ~5s
//	curl http://localhost:4000/slow & sleep 1; kill %1         # cancel partway, watch server log
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"time"
)

// contextKey is an unexported type so keys from other packages can never
// collide with ours — see 02-requests-responses-context/03-context.md.
type contextKey string

const requestIDKey contextKey = "requestID"

func generateID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// withRequestID attaches a request ID to the context. In a real app this
// runs in middleware (module 03) so every handler gets it for free.
func withRequestID(r *http.Request) *http.Request {
	id := generateID()
	ctx := context.WithValue(r.Context(), requestIDKey, id)
	return r.WithContext(ctx)
}

func requestIDFrom(ctx context.Context) string {
	id, ok := ctx.Value(requestIDKey).(string)
	if !ok {
		return "unknown"
	}
	return id
}

// layerA, layerB, layerC simulate a call chain several functions deep —
// none of them take an explicit requestID parameter, it travels on ctx.
func layerA(ctx context.Context) string { return layerB(ctx) }
func layerB(ctx context.Context) string { return layerC(ctx) }
func layerC(ctx context.Context) string { return "request ID at layer C: " + requestIDFrom(ctx) }

func requestIDHandler(w http.ResponseWriter, r *http.Request) {
	r = withRequestID(r)
	fmt.Fprintln(w, layerA(r.Context()))
}

func slowHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	select {
	case <-time.After(5 * time.Second):
		fmt.Fprintln(w, "finished the slow work")
	case <-ctx.Done():
		// Client disconnected (or a deadline fired) before the work
		// finished. Nothing to write back — the connection is gone —
		// but we stop doing pointless work and log why.
		log.Printf("slow handler aborted: %v", ctx.Err())
		return
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /request-id", requestIDHandler)
	mux.HandleFunc("GET /slow", slowHandler)

	log.Println("starting server on :4000")
	log.Fatal(http.ListenAndServe(":4000", mux))
}
