# 03.3 — Recovery, security headers, CORS, and rate limiting

Four middleware every production `net/http` service ends up writing.
Each one here is short enough to own outright — no library needed, though
libraries exist for all of these once you understand what they do.

## Panic recovery

Module 00 mentioned `http.Server` recovers panics *per connection* on its
own — but that recovery just logs a stack trace and closes the TCP
connection; the client gets a broken/empty response, not a clean `500`.
Your own recovery middleware fixes that:

```go
func recoverPanic(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer func() {
            if err := recover(); err != nil {
                w.Header().Set("Connection", "close") // tell the client not to reuse this conn
                writeError(w, http.StatusInternalServerError, "internal server error")
                log.Printf("panic: %v\n%s", err, debug.Stack())
            }
        }()
        next.ServeHTTP(w, r)
    })
}
```

`defer` + `recover()` only catches a panic on the **same goroutine** it's
deferred on. If a handler spawns its own goroutine (e.g. `go doSomething()`)
and that goroutine panics, this middleware does not catch it — that panic
crashes the whole process, because it's unrecovered on a different
goroutine's stack. Any goroutine a handler spawns needs its own
`recover()` if it can panic. This is a real, sharp edge — write it down
now, it'll save you a production outage later.

`w.Header().Set("Connection", "close")` matters for a subtler reason: if
the panic happened partway through writing a response, the connection may
be in a corrupted state for HTTP/1.1 keep-alive (the client can't reliably
tell where one response ends and the next begins). Telling the client to
close and reconnect is safer than reusing a connection that might be in an
inconsistent state.

## Security headers

A small, fixed set of response headers meaningfully reduce common
browser-side attack surface, and cost nothing to set on every response:

```go
func secureHeaders(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Security-Policy", "default-src 'self'")
        w.Header().Set("X-Content-Type-Options", "nosniff")
        w.Header().Set("X-Frame-Options", "deny")
        w.Header().Set("Referrer-Policy", "origin-when-cross-origin")
        next.ServeHTTP(w, r)
    })
}
```

- `X-Content-Type-Options: nosniff` — stops browsers from "guessing" a
  response's content type from its bytes rather than trusting your
  `Content-Type` header (MIME-sniffing has been a source of real XSS bugs:
  a file you serve as `text/plain` getting sniffed and executed as HTML).
- `X-Frame-Options: deny` — prevents your pages from being embedded in an
  `<iframe>` on another site (clickjacking defense).
- `Content-Security-Policy` — much larger topic on its own; `default-src
  'self'` is a reasonable starting point (only load resources from your
  own origin) that you'll loosen deliberately per-directive as needed
  (e.g. adding a CDN for fonts) — never start from an empty/permissive CSP
  "to fix later," start restrictive and open specific holes.
- `Referrer-Policy` — controls how much of your URL leaks to external
  sites when a user clicks an outbound link from your pages.

This must run early in the chain (headers apply to every response,
including error responses from deeper middleware) and, per the
`ResponseWriter` ordering rule from module 00, **before** anything downstream
calls `WriteHeader`.

## CORS

Needed the moment your API is called from browser JavaScript running on a
different origin than the API itself (a common shape: frontend on
`app.example.com`, API on `api.example.com`). Without it, the browser's
same-origin policy blocks the response from ever reaching the calling
JavaScript, even though the HTTP request itself succeeded.

```go
func cors(allowedOrigin string) middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
            w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
            w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

            if r.Method == http.MethodOptions {
                // Preflight request — the browser asking permission before
                // the real request. Answer it here, don't forward to the
                // real handler (there's no real handler for OPTIONS).
                w.WriteHeader(http.StatusNoContent)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}
```

`Access-Control-Allow-Origin: *` (wildcard, any origin) is tempting and
fine for a fully public, unauthenticated API — but **never combine it with
cookies/credentials**: browsers explicitly refuse to expose credentialed
responses to a wildcard-origin CORS response, and setting both is a sign
the CORS config wasn't thought through, not a working shortcut. If your
API is credentialed (cookies, module 05), enumerate exact allowed origins.

## A simple in-memory rate limiter

Token-bucket per client IP, using `golang.org/x/time/rate` (a standard
extended-library package, not a random third party):

```go
type client struct {
    limiter  *rate.Limiter
    lastSeen time.Time
}

var (
    mu      sync.Mutex
    clients = make(map[string]*client)
)

func rateLimit(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // r.RemoteAddr is "ip:port" — SplitHostPort it before using it as a
        // map key. Keying on the raw string is a real bug: the port is
        // different on every new connection, so every connection gets its
        // own fresh limiter and nothing ever actually gets throttled. This
        // is exactly the kind of thing that looks correct on read and only
        // shows up once you load-test it — see the runnable example, where
        // this was caught by firing concurrent requests, not by inspection.
        ip, _, err := net.SplitHostPort(r.RemoteAddr)
        if err != nil {
            ip = r.RemoteAddr
        }
        // (see also module 00's note on trusting RemoteAddr's identity behind a proxy)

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
```

This is a real, workable **single-instance** rate limiter — the `clients`
map lives in one process's memory. The moment you run more than one
replica (which module 11's Kubernetes deployment does by default, for
availability), each replica has its own independent map and limits, so the
*effective* limit becomes `perReplicaLimit × replicaCount` — not what you
configured. Production multi-replica rate limiting needs a shared store
(Redis is the standard choice) so every replica checks the same counters —
noted here so you don't ship the in-memory version to a multi-replica
deployment and wonder why the limit "doesn't work." The `clients` map also
needs periodic cleanup (an unbounded map keyed by every distinct IP ever
seen is itself a memory leak) — the runnable example includes a background
goroutine that evicts stale entries.

## Run it

```bash
cd 03-middleware/code/03-full-stack
go run .

curl -i http://localhost:4000/                                       # note the security headers
curl -i -X OPTIONS http://localhost:4000/api/data -H "Origin: http://other.example.com"
for i in $(seq 1 8); do curl -s -o /dev/null -w "%{http_code}\n" http://localhost:4000/api/data; done  # watch 429s kick in
curl -i http://localhost:4000/panic                                  # clean 500, server keeps running
```

## Module 03 summary

- Middleware is just `func(http.Handler) http.Handler` — no framework
  needed to write it, and everything built on `http.Handler` composes with
  it automatically.
- Order in the chain is a real design decision: recovery must wrap
  everything that can panic; anything reading context.Value must run after
  whatever middleware sets it.
- Wrapping `ResponseWriter` (to capture status codes, etc.) means you
  should explicitly forward optional interfaces like `http.Flusher` if
  your middleware needs to preserve them.
- Recovery only catches panics on the same goroutine — spawned goroutines
  need their own.
- Naive rate limiting is per-process; it silently stops meaning what you
  configured once you run multiple replicas (Kubernetes, module 11).

The `app/` capstone starts here: `../app/` now wires `requestID`,
`logRequests`, `recoverPanic`, and `secureHeaders` into the `application`
struct pattern from module 00 — this becomes the base every later module
builds on.

Next: Module 04 (`04-templates-static-files/`) — rendering HTML with
`html/template` and serving static assets safely.
