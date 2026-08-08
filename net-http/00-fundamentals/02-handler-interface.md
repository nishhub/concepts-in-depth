# 00.2 — The http.Handler interface

This is the single most important type in the entire package. Almost
everything else — `ServeMux`, middleware, third-party routers like chi —
exists only to produce or wrap values of this interface.

## The interface itself

```go
package http

type Handler interface {
    ServeHTTP(w ResponseWriter, r *Request)
}
```

One method. That's the whole contract: given a `ResponseWriter` to write a
response to, and a `*Request` describing what came in, do something and
write a response. Anything that implements this method can be handed to
`http.Server` (or wrapped by other things that also implement it — that's
the entire middleware pattern, see module 03).

## ResponseWriter and Request, at a glance

```go
type ResponseWriter interface {
    Header() http.Header        // map[string][]string — set before WriteHeader/Write
    Write([]byte) (int, error)  // writes the body; implicitly sends 200 + headers first
                                  // if WriteHeader hasn't been called yet
    WriteHeader(statusCode int) // sends status line + headers; call BEFORE first Write
}

type Request struct {
    Method     string        // "GET", "POST", ...
    URL        *url.URL      // .Path, .RawQuery, .Query()
    Header     http.Header   // request headers
    Body       io.ReadCloser // request body — read once, then it's drained
    Host       string
    RemoteAddr string
    Context()  context.Context // request-scoped context — module 02
    // ... and more: Form, PostForm, MultipartForm, Cookies(), etc.
}
```

The **ordering rule** for `ResponseWriter` trips up almost everyone at
first: headers must be set, then `WriteHeader` (explicitly or implicitly)
locks them in, and after that you can only write body bytes. Calling
`w.Header().Set(...)` *after* the first `w.Write(...)` has no effect —
the headers already went out on the wire.

```
 handler code:                     what goes on the wire:

 w.Header().Set("X-A", "1")    →   (buffered, not sent yet)
 w.Header().Set("X-B", "2")    →   (buffered, not sent yet)
 w.WriteHeader(201)            →   HTTP/1.1 201 Created\r\n
                                    X-A: 1\r\n
                                    X-B: 2\r\n
                                    \r\n
 w.Write([]byte("hi"))         →   hi
 w.Header().Set("X-C", "3")    →   NO EFFECT — too late, headers already sent
```

If you never call `WriteHeader` yourself, the first call to `Write`
implicitly sends `200 OK` with whatever headers were set before that point.
This is why "set headers, then write status, then write body" is the rule
to internalize now — module 02 covers every practical case (JSON, errors,
streaming) built on top of it.

## HandlerFunc: adapting a plain function into a Handler

Writing a full type with a `ServeHTTP` method every time you want to handle
a route is tedious. `net/http` gives you an adapter:

```go
type HandlerFunc func(ResponseWriter, *Request)

func (f HandlerFunc) ServeHTTP(w ResponseWriter, r *Request) {
    f(w, r)
}
```

This is a function type that *also* has a method — a pattern worth
understanding on its own, not just memorizing. `HandlerFunc` is a defined
type whose underlying type is `func(ResponseWriter, *Request)`, and Go lets
you attach methods to any named type you define (not just structs). So any
plain function with that signature can be *converted* (not called — cast)
to `HandlerFunc`, and the moment it is, it satisfies `Handler`, because its
`ServeHTTP` method just calls itself.

```
   your plain function                  http.HandlerFunc(yourFunc)
 func(w, r) { ... }          ──cast──►   ┌─────────────────────────┐
                                          │ type with ServeHTTP()   │──► satisfies http.Handler
                                          │ that calls your func    │
                                          └─────────────────────────┘
```

This is why you'll see both of these in real code, and they mean the same
thing:

```go
http.Handle("/ping", http.HandlerFunc(pingHandler))  // explicit cast
http.HandleFunc("/ping", pingHandler)                 // HandleFunc does the cast for you
```

`HandleFunc` is a convenience wrapper — it just does
`Handle(pattern, HandlerFunc(fn))` internally. Reach for `HandleFunc` day to
day; you need the underlying mechanism only when you're writing something
generic that must accept *any* `Handler` (e.g. middleware, covered in
module 03) — the caller might hand you a plain func, a struct with
dependencies, or another wrapped handler, and your code shouldn't care.

## Why a custom struct handler, not just a function

Plain functions are enough for stateless handlers, but real handlers need
dependencies: a database connection, a logger, a template cache. The
idiomatic pattern is a struct holding those dependencies, with methods that
serve as handlers:

```go
type application struct {
    logger *slog.Logger
    db     *sql.DB
}

func (app *application) listUsers(w http.ResponseWriter, r *http.Request) {
    // app.db and app.logger are in scope here — no globals needed
}
```

`app.listUsers` (a *method value*) already has the signature
`func(http.ResponseWriter, *http.Request)`, so it can be passed straight to
`http.HandleFunc` or `mux.HandleFunc`. This is the pattern the rest of this
course (and `app/`) uses throughout — see module 08 for the full
application-structure writeup. It's also exactly how Let's Go structures its
`application` type — this is the standard idiom, not something specific to
this course.

## Run it

Open `code/01-hello-world/main.go` next to this file and run it:

```bash
cd 00-fundamentals/code/01-hello-world
go run .
# in another terminal:
curl -i http://localhost:4000/
curl -i http://localhost:4000/hello
```

Then `code/02-custom-handler-type/main.go`, which shows the struct-with-
dependencies pattern and a hand-written `ServeHTTP` method side by side with
`HandlerFunc`, so you can see both forms satisfying the same interface.

Next: `03-server-and-listenandserve.md` — what `ListenAndServe` actually
does, the `http.Server` struct, and why `http.DefaultServeMux` is a
production footgun.
