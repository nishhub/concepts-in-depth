// 03-full-stack combines recovery, security headers, CORS, and a
// per-IP rate limiter into one chain. Run with `go run .`:
//
//	curl -i http://localhost:4000/                                        # security headers
//	curl -i -X OPTIONS http://localhost:4000/api/data -H "Origin: http://other.example.com"
//	for i in $(seq 1 8); do curl -s -o /dev/null -w "%{http_code}\n" http://localhost:4000/api/data; done
//	curl -i http://localhost:4000/panic                                    # clean 500
package main

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"runtime/debug"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type middleware func(http.Handler) http.Handler

func chain(h http.Handler, mws ...middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(errorResponse{Error: message})
}

// --- recovery ---

func recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				w.Header().Set("Connection", "close")
				writeError(w, http.StatusInternalServerError, "internal server error")
				log.Printf("panic: %v\n%s", err, debug.Stack())
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// --- security headers ---

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "deny")
		w.Header().Set("Referrer-Policy", "origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

// --- CORS ---

func cors(allowedOrigin string) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// --- rate limiting ---

type client struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var (
	mu      sync.Mutex
	clients = make(map[string]*client)
)

func init() {
	// Periodic cleanup so `clients` doesn't grow forever — a real, if
	// small-scale, memory leak if omitted.
	go func() {
		for {
			time.Sleep(time.Minute)
			mu.Lock()
			for ip, c := range clients {
				if time.Since(c.lastSeen) > 3*time.Minute {
					delete(clients, ip)
				}
			}
			mu.Unlock()
		}
	}()
}

func rateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// r.RemoteAddr is "ip:port" — the port is different on every new
		// connection, so keying on the raw string (a real bug caught by
		// actually testing this example, not just reading the code) gives
		// every connection its own fresh limiter and never rate-limits
		// anything. SplitHostPort to key on the IP alone.
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr // fall back to the raw value if it wasn't host:port
		}

		mu.Lock()
		c, exists := clients[ip]
		if !exists {
			c = &client{limiter: rate.NewLimiter(2, 4)} // 2 req/sec, burst of 4
			clients[ip] = c
		}
		c.lastSeen = time.Now()
		allowed := c.limiter.Allow()
		mu.Unlock()

		if !allowed {
			writeError(w, http.StatusTooManyRequests, "rate limit exceeded")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// --- handlers ---

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("home\n"))
}

func apiData(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(`{"data":"hello"}` + "\n"))
}

func panicky(w http.ResponseWriter, r *http.Request) {
	panic("deliberate panic for the recovery middleware demo")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", home)
	mux.HandleFunc("GET /api/data", apiData)
	mux.HandleFunc("OPTIONS /api/data", apiData) // reached only if cors doesn't short-circuit first
	mux.HandleFunc("GET /panic", panicky)

	handler := chain(mux,
		recoverPanic,               // outermost: must wrap everything that can panic
		secureHeaders,
		cors("http://localhost:3000"),
		rateLimit,
	)

	log.Println("starting server on :4000")
	log.Fatal(http.ListenAndServe(":4000", handler))
}
