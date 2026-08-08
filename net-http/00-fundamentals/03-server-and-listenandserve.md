# 00.3 — http.Server, ListenAndServe, and the DefaultServeMux trap

## What ListenAndServe actually does

```go
http.ListenAndServe(":4000", someHandler)
```

is shorthand for:

```go
server := &http.Server{
    Addr:    ":4000",
    Handler: someHandler,
}
server.ListenAndServe()
```

`server.ListenAndServe()` in turn:
1. Opens a TCP listener on the given address (`net.Listen("tcp", ":4000")`).
2. Loops calling `Accept()` on it forever, getting one `net.Conn` per
   incoming connection.
3. Spawns a goroutine per connection that reads HTTP requests off it and,
   for each one, calls `server.Handler.ServeHTTP(w, r)`.

If `Handler` is `nil` — which is what happens if you call the *package-level*
`http.ListenAndServe(addr, nil)` — it falls back to `http.DefaultServeMux`,
a `*ServeMux` that lives as a global variable inside the `net/http` package
itself.

## Why DefaultServeMux is a production footgun

`http.HandleFunc("/foo", ...)` (package-level, no receiver) registers routes
on that same global `DefaultServeMux`. This seems convenient in tutorials,
but it's a real problem in production code:

- **Any imported package can register routes on it.** Some dependency you
  `import "_"` for side effects (a surprising number of debugging/profiling
  packages do this — `net/http/pprof` is a famous example: importing it for
  its side effects silently adds `/debug/pprof/*` routes to
  `DefaultServeMux`) can add routes to your server without you writing a
  single `Handle` call yourself.
- **It's global mutable state**, shared across your whole binary and every
  test that runs in the same process — tests that register handlers on
  `DefaultServeMux` can bleed into each other.
- **You can't have two independent servers** (e.g. a public API server and
  an internal metrics server, module 10) cleanly if both default to the
  same global mux.

The fix, and the pattern used everywhere from here on: **always construct
your own `*http.ServeMux`** with `http.NewServeMux()`, register routes on
that, and pass it explicitly as `Handler`:

```go
mux := http.NewServeMux()
mux.HandleFunc("/foo", fooHandler)

server := &http.Server{
    Addr:    ":4000",
    Handler: mux,
}
log.Fatal(server.ListenAndServe())
```

Never call the package-level `http.Handle` / `http.HandleFunc` /
`http.ListenAndServe(addr, nil)` in real code — only ever the methods on a
mux and server value you constructed yourself.

## Why you construct http.Server explicitly (not just ListenAndServe)

`http.ListenAndServe(addr, handler)` is a convenience function with no way
to configure timeouts, TLS settings, or a custom logger. Constructing
`&http.Server{...}` yourself gives you access to fields you will need in
production (module 09 covers each in depth):

```go
server := &http.Server{
    Addr:         ":4000",
    Handler:      mux,
    IdleTimeout:  time.Minute,
    ReadTimeout:  5 * time.Second,
    WriteTimeout: 10 * time.Second,
    ErrorLog:     slog.NewLogLogger(logger.Handler(), slog.LevelError),
}
```

Without `ReadTimeout`/`WriteTimeout`/`IdleTimeout` set, a client that opens
a connection and trickles bytes in slowly (or never sends anything) can tie
up a connection goroutine indefinitely — this is the basis of "slowloris"
style resource exhaustion, and it's one of the most common things missing
from tutorial code that actually matters in production. We set these
properly in module 09; for now, know the fields exist and why the zero
value (no timeout) isn't safe to ship.

## The request lifecycle, end to end

```
 client                    http.Server                    your code
   │                            │                              │
   │──TCP connect──────────────►│                               │
   │                            │ Accept() → spawn goroutine    │
   │──HTTP request bytes───────►│                               │
   │                            │ parse into *http.Request       │
   │                            │──ServeHTTP(w, r)──────────────►│
   │                            │                                │ mux matches pattern
   │                            │                                │ → dispatches to handler
   │                            │                                │ handler reads r,
   │                            │                                │ writes to w
   │                            │◄───────────────────────────────│
   │                            │ (Write calls buffer/flush to    │
   │                            │  the underlying net.Conn)       │
   │◄──HTTP response bytes──────│                                │
   │                            │ (keep-alive: loop, wait for     │
   │                            │  next request on same conn,     │
   │                            │  up to IdleTimeout)             │
```

## Run it

`code/03-explicit-server/main.go` shows the difference concretely: a
package-level `http.HandleFunc` call (commented, with an explanation of why
it's there) next to the `http.NewServeMux()` + `&http.Server{}` version you
should actually use. Run it and hit both routes:

```bash
cd 00-fundamentals/code/03-explicit-server
go run .
curl -i http://localhost:4000/
curl -i http://localhost:4000/healthz
```

Next: `04-request-response-lifecycle.md` — reading everything off a
`*http.Request` you'll actually need (method, path, query, headers, body,
remote addr) before we get to routing properly in module 01.
