# 02.3 — context.Context: cancellation and request-scoped values

`context.Context` is how Go propagates two things through a call chain
without threading extra parameters through every function signature:
**cancellation/deadlines**, and (more narrowly) **request-scoped values**.
In an HTTP server, every incoming request gets its own `context.Context`,
reachable via `r.Context()`.

## Why it exists: the problem it solves

```
 client                 your handler                  database
   │                          │                              │
   │──HTTP request───────────►│                               │
   │      (client hangs up    │──query, takes 8 seconds──────►│
   │       up after 2s)        │                               │
   │╳ (gone)                   │   (still running, still       │
   │                            │    holding a DB connection,   │
   │                            │    for a client that's gone)  │
```

Without cancellation, your handler's goroutine and the DB connection it's
using keep working on behalf of a client that already disconnected —
wasted work, and under load, a real path to resource exhaustion (every
abandoned request holds a connection-pool slot until its query finishes).
`context.Context` gives you a signal you can check, or that a
context-aware API (like `database/sql`, module 06) checks *for* you, to
stop early.

## The type, and what it actually is

```go
type Context interface {
    Deadline() (deadline time.Time, ok bool)
    Done() <-chan struct{} // closed when the context is canceled/expires
    Err() error             // nil until Done is closed, then explains why
    Value(key any) any       // request-scoped value lookup — use sparingly, see below
}
```

`r.Context()` on an incoming request is automatically canceled by
`http.Server` when the underlying connection closes (client disconnect) or
— on Go versions with `Server.BaseContext`/request contexts wired to
timeouts — when a configured timeout elapses. You almost never construct a
root context yourself in a handler; you derive a *child* context from
`r.Context()` for narrower scopes:

```go
func handler(w http.ResponseWriter, r *http.Request) {
    ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
    defer cancel() // ALWAYS call cancel, even if the timeout never fires —
                     // otherwise the context's internal timer leaks until
                     // it naturally expires

    result, err := db.QueryContext(ctx, "SELECT ...") // stops early if ctx is done
    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {
            writeError(w, http.StatusGatewayTimeout, "database took too long")
            return
        }
        if errors.Is(err, context.Canceled) {
            return // client disconnected — nothing to send back, don't bother writing
        }
        // ... other error handling
    }
}
```

`defer cancel()` is not optional — skipping it is a real, common resource
leak: every `context.WithTimeout`/`WithCancel` starts an internal timer or
goroutine that only stops early if you call the returned `cancel` function;
otherwise it lingers until the deadline naturally passes.

## Context propagation through a call chain

```
 r.Context()  (canceled when client disconnects)
      │
      ▼
 context.WithTimeout(ctx, 3s)   ── handler-level deadline
      │
      ▼
 context.WithValue(ctx, requestIDKey, id)  ── attach request ID (module 03's middleware)
      │
      ▼
 passed into: db.QueryContext(ctx, ...)
              http.NewRequestWithContext(ctx, ...)  (outbound calls to other services)
              your own functions, as their FIRST parameter by convention
```

Every context-aware standard-library function (`database/sql`'s
`*Context` methods, `net/http`'s `http.NewRequestWithContext`) watches
`ctx.Done()` internally and aborts its work early if it fires — this is
*why* you pass `ctx` all the way down, not just at the top: cancellation
only actually stops work at whichever layer is watching for it, and the
DB driver / outbound HTTP client are exactly the layers doing real,
worth-stopping work.

## context.Value: request-scoped data, used narrowly

`context.WithValue` lets you attach a key-value pair that's readable
anywhere further down the call chain — commonly used for a request ID,
authenticated user, or trace ID set by middleware (module 03) and read
deep inside handler/service code without threading it through every
function signature.

```go
type contextKey string
const requestIDKey contextKey = "requestID"

ctx := context.WithValue(r.Context(), requestIDKey, generateID())
r = r.WithContext(ctx) // Request is immutable — WithContext returns a NEW *Request

// deeper in the call chain:
id, ok := r.Context().Value(requestIDKey).(string)
```

Two rules that prevent real bugs:
- **Use an unexported custom type for the key** (`type contextKey string`
  here), never a bare string or int. If you used a plain `string` key like
  `"requestID"`, any other package that also happens to use the same
  string as a context key would collide with yours — an unexported named
  type make collisions a compile error instead of a silent runtime bug,
  since no other package can construct your key type.
- **Don't put things in context.Value that are actually function
  parameters in disguise** — a database connection, a config struct, a
  logger — those belong as explicit fields on your `application` struct
  (module 08) or explicit function arguments. `context.Value` is for data
  that's genuinely *request-scoped and cuts across layers you don't
  control the signatures of* (request ID, trace span, auth principal) —
  overusing it turns your data flow implicit and hard to trace, which is
  exactly the failure mode Go's explicit-parameter style is trying to
  avoid elsewhere.

## Run it

`code/03-context-propagation` has two handlers: one that simulates a slow
downstream call and demonstrates the client-disconnect case (start the
request, kill curl with Ctrl-C partway through, watch the server log the
cancellation instead of finishing pointless work), and one that shows a
request ID set once and read from three different "layers" of function
calls via context.

```bash
cd 02-requests-responses-context/code/03-context-propagation
go run .

curl -i http://localhost:4000/request-id
curl -i http://localhost:4000/slow          # let it finish (5s)
curl -i http://localhost:4000/slow & sleep 1; kill %1   # cancel partway — watch the server log
```

## Module 02 summary

- Decode JSON strictly (`DisallowUnknownFields`, check `dec.More()`) and
  always cap body size with `http.MaxBytesReader`.
- Prefer `r.PostForm` over `r.Form` when you specifically want body data —
  `r.Form` silently includes query-string values too.
- Marshal JSON responses *before* calling `WriteHeader`, so a marshal
  failure never leaves you having already committed a status code.
- Settle on one error-response shape and use it everywhere.
- Derive contexts from `r.Context()`, always `defer cancel()`, and pass
  `ctx` through to every context-aware call (DB, outbound HTTP) so
  cancellation actually stops real work, not just your own function.
- Use `context.Value` narrowly (request ID, trace ID, auth principal) with
  unexported key types — not as a substitute for explicit parameters.

Next: Module 03 (`03-middleware/`) — the middleware pattern itself: how
wrapping `http.Handler` values composes logging, recovery, auth, and
request IDs (the exact pattern context.Value above needs) into a clean
chain.
