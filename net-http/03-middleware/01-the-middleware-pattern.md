# 03.1 — The middleware pattern: Handler wrapping Handler

Middleware is not a special language feature or a `net/http` API — it's a
direct consequence of `http.Handler` being an interface (module 00). Once
you internalize the shape, you can write any middleware from scratch
without a library.

## The shape

A middleware is a function that takes a `Handler` and returns a new
`Handler` that wraps it:

```go
func middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // ... code that runs BEFORE the wrapped handler ...
        next.ServeHTTP(w, r)
        // ... code that runs AFTER the wrapped handler ...
    })
}
```

That's the entire pattern. `func(http.Handler) http.Handler` — takes a
handler, returns a handler. Because the return value is itself a `Handler`,
you can feed it into another middleware, and another, building a chain of
nested calls:

```
 request
    │
    ▼
 ┌──────────────────────────────────────────────────────┐
 │ logMiddleware(                                          │
 │   before: record start time                              │
 │   ┌────────────────────────────────────────────────┐    │
 │   │ recoverMiddleware(                                │    │
 │   │   before: defer a recover() call                   │    │
 │   │   ┌──────────────────────────────────────────┐    │    │
 │   │   │ authMiddleware(                             │    │    │
 │   │   │   before: check auth header                  │    │    │
 │   │   │   ┌────────────────────────────────────┐    │    │    │
 │   │   │   │      YOUR ACTUAL HANDLER              │    │    │    │
 │   │   │   └────────────────────────────────────┘    │    │    │
 │   │   │   after: (nothing)                            │    │    │
 │   │   │ )                                             │    │    │
 │   │   └──────────────────────────────────────────┘    │    │
 │   │   after: (recover() would catch a panic here)       │    │
 │   │ )                                                    │    │
 │   └────────────────────────────────────────────────┘    │
 │   after: log method, path, status, duration                │
 │ )                                                          │
 └──────────────────────────────────────────────────────┘
    │
    ▼
 response
```

Each layer wraps the next. Code before `next.ServeHTTP(w, r)` runs on the
way *in* (outermost middleware first); code after it runs on the way *out*
(outermost middleware last) — this is a call stack, not a pipeline, and
that ordering is exactly why `defer recover()` inside a middleware can
catch a panic from *any* handler nested inside it: a panic unwinds the Go
call stack, and the middleware's deferred `recover()` is sitting right
there on that same stack.

## Why next.ServeHTTP, not next(w, r)

`next` is typed as `http.Handler`, not a plain function — so you call its
method, `next.ServeHTTP(w, r)`, not `next(w, r)`. This is a direct
consequence of the interface from module 00: middleware doesn't care
*what* `next` actually is (a single handler, a mux, another middleware-
wrapped handler) — it only needs the one guaranteed method every `Handler`
has.

## A minimal, complete example: logging middleware

```go
func logRequests(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        next.ServeHTTP(w, r) // hands off to whatever this wraps
        log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
    })
}

mux := http.NewServeMux()
mux.HandleFunc("/", home)

wrapped := logRequests(mux) // wrap the WHOLE mux — applies to every route
log.Fatal(http.ListenAndServe(":4000", wrapped))
```

Notice `logRequests` returns an `http.Handler` — the exact same type
`http.Server.Handler` expects. This is why middleware composes with
*everything* else in this course: a wrapped mux is itself indistinguishable
from an unwrapped one to anything downstream. `http.Server` doesn't know or
care that its `Handler` is actually four layers of middleware around a mux
— it just calls `ServeHTTP`.

## Capturing the response: why you sometimes need to wrap ResponseWriter too

The logging example above logs method/path/duration, but not the response
status code — because `http.ResponseWriter` doesn't expose "what status
code did the handler send" after the fact; you only see it at the moment
`WriteHeader` is called. To log it, you wrap `ResponseWriter` itself in a
type that intercepts the call:

```go
type statusRecorder struct {
    http.ResponseWriter
    status int
}

func (r *statusRecorder) WriteHeader(status int) {
    r.status = status
    r.ResponseWriter.WriteHeader(status) // still forward it — the real client needs it
}

func logRequests(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK} // default if WriteHeader is never called
        start := time.Now()
        next.ServeHTTP(rec, r) // pass the WRAPPER down, not the original w
        log.Printf("%s %s %d %s", r.Method, r.URL.Path, rec.status, time.Since(start))
    })
}
```

The trick: `statusRecorder` embeds `http.ResponseWriter`, so it gets `Write`
and `Header` for free through Go's embedding/promotion, and only overrides
`WriteHeader` to intercept the status code while still forwarding the call.
`next.ServeHTTP(rec, r)` — passing `rec`, not `w` — is what makes the
handler nested inside unknowingly write through your interceptor. This
exact wrapper pattern is also *why* `http.Flusher` type assertions can fail
after wrapping (mentioned in module 02): `statusRecorder` only implements
`ResponseWriter`, not `Flusher`, even though the underlying `w` might — the
wrapper needs to explicitly forward every optional interface it wants to
preserve. `03-common-middleware.md` shows the fix.

## Run it

```bash
cd 03-middleware/code/01-basic-middleware
go run .
curl -i http://localhost:4000/
curl -i http://localhost:4000/missing
```

Watch the server's stdout — the status-code-aware logging middleware prints
a line per request, including the real status code for the 404.

Next: `02-chaining-and-composition.md` — composing several middleware
cleanly, and applying different stacks to different route groups.
