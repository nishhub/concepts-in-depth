# 03.2 — Chaining middleware cleanly, and per-route-group stacks

## The naked nesting problem

Wrapping middleware by hand nests function calls, and it gets unreadable
past two or three:

```go
handler := logRequests(recoverPanic(secureHeaders(requestID(mux))))
```

The order is right-to-left and easy to get backwards under review. A tiny
helper fixes the readability without adding a dependency:

```go
type middleware func(http.Handler) http.Handler

func chain(h http.Handler, mws ...middleware) http.Handler {
    for i := len(mws) - 1; i >= 0; i-- { // apply LAST middleware first, so
        h = mws[i](h)                      // it ends up OUTERMOST... wait, see below
    }
    return h
}
```

Get the iteration direction right by reasoning from the outcome you want,
not by pattern-matching: if you call `chain(mux, A, B, C)` and want request
flow to go `A → B → C → mux` (A runs first, outermost), you need
`A(B(C(mux)))`. Building that means wrapping `mux` with `C` first
(innermost), then wrapping *that* with `B`, then with `A` — i.e. **iterate
the slice back to front**, which is exactly what the loop above does
(`i` from `len-1` down to `0` means `C` is applied before `B` before `A`).
Read `code/02-middleware-chain/chain.go` and trace one request through it
by hand until this stops requiring the comment.

```go
handler := chain(mux, requestID, logRequests, recoverPanic, secureHeaders)
// flow: requestID → logRequests → recoverPanic → secureHeaders → mux → (unwind in reverse)
```

## Order matters, concretely

Where you put a middleware in the chain changes its behavior, not just
readability:

- **`recoverPanic` should be as close to outermost as reasonably possible**
  (only request-ID assignment, if any, goes further out) — if a panic
  happens inside `logRequests` itself (unlikely, but the principle holds
  for any middleware that could panic) and `recoverPanic` is nested
  *inside* it, the panic isn't caught and the connection dies uncleanly.
  Recovery needs to be able to catch panics from *everything* it wraps.
- **`requestID` needs to run before `logRequests`** if your logging
  middleware wants to include the request ID in its log line — middleware
  can only read what earlier (more outward) middleware already put on the
  context.
- **Auth middleware runs after logging** in most designs (log every
  request, including rejected ones) but **before** the actual handler
  (obviously) — but whether an auth failure itself gets logged with as
  much detail as a success is a real design decision, not a default.

```
 requestID → logRequests → recoverPanic → secureHeaders → auth → handler
    │             │              │               │           │
    │             │              │               │           └─ only runs if authorized
    │             │              │               └─ CSP/HSTS/etc, cheap, always run
    │             │              └─ must wrap everything that could panic below it
    │             └─ wants the request ID already on context (runs after requestID)
    └─ needs to run first so everything below can read it from context
```

## Per-route-group stacks with the standard mux

Unlike chi (module 01), the standard mux has no built-in "apply this
middleware only to this group of routes." You get the same effect by
building two muxes (or sub-handlers) and mounting one inside the other, or
by wrapping only specific registrations before adding them:

```go
publicMux := http.NewServeMux()
publicMux.HandleFunc("GET /health", healthCheck)

adminMux := http.NewServeMux()
adminMux.HandleFunc("GET /admin/users", listUsers)
adminHandler := requireAuth(adminMux) // ONLY this subtree gets auth middleware

mux := http.NewServeMux()
mux.Handle("/", publicMux)
mux.Handle("/admin/", adminHandler)

globalHandler := chain(mux, requestID, logRequests, recoverPanic, secureHeaders)
```

This is more manual than chi's `r.Route("/admin", func(r chi.Router) {...})`,
but it's the same underlying idea — a subtree gets its own wrapped
`Handler`, mounted at a prefix on the outer mux — and it costs zero extra
dependencies. For an API with many distinct permission tiers and deep
nesting, this is exactly the point where chi's ergonomics start paying for
themselves (module 01's recommendation stands: know both, choose per
project).

## Run it

```bash
cd 03-middleware/code/02-middleware-chain
go run .

curl -i http://localhost:4000/health              # public, no auth
curl -i http://localhost:4000/admin/users           # 401 — no Authorization header
curl -i -H "Authorization: Bearer secret" http://localhost:4000/admin/users
```

Watch stdout: every request is logged (including the rejected `/admin`
request), because `logRequests` sits outside `requireAuth` in the chain for
the admin subtree.

Next: `03-common-middleware.md` — recovery, security headers, CORS, and a
simple rate limiter, each explained for what production concern it
actually addresses.
