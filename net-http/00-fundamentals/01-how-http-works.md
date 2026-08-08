# 00.1 — HTTP itself, and where net/http sits

Before touching Go code, you need the protocol clearly in your head, because
every abstraction in `net/http` is a thin wrapper around these exact
mechanics — nothing is hidden from you, it's just typed.

## HTTP is text over a TCP connection

A client opens a TCP connection to a server on a port (usually 80 for HTTP,
443 for HTTPS) and sends plain text that looks like this:

```
GET /users/42?active=true HTTP/1.1\r\n
Host: example.com\r\n
User-Agent: curl/8.4.0\r\n
Accept: */*\r\n
\r\n
```

That's it — a request line, a set of `Header: value` lines, a blank line,
then an optional body. The server reads that text off the socket, parses
it, and writes back equally plain text:

```
HTTP/1.1 200 OK\r\n
Content-Type: application/json\r\n
Content-Length: 27\r\n
\r\n
{"id":42,"name":"Ada"}
```

You can prove this to yourself right now without any Go code, using `nc`
(netcat) or plain `curl -v`:

```bash
curl -v https://example.com/ 2>&1 | head -20
```

The `-v` flag shows you the literal request lines curl sent (prefixed `>`)
and the literal response lines it got back (prefixed `<`). Everything
`net/http` gives you as `req.Method`, `req.Header`, `req.URL.Query()`, etc.
is just a parsed, typed view over that text.

## Request anatomy

```
┌─────────────────────────────────────────────────────────┐
│ GET /users/42?active=true HTTP/1.1                       │  ← request line:
│                                                            │    METHOD  PATH?QUERY  VERSION
├─────────────────────────────────────────────────────────┤
│ Host: example.com                                         │  ← headers:
│ User-Agent: curl/8.4.0                                    │    Key: Value, one per line
│ Accept: */*                                                │
│ Content-Type: application/json                             │
│ Content-Length: 27                                          │
├─────────────────────────────────────────────────────────┤
│ (blank line — separates headers from body)                  │
├─────────────────────────────────────────────────────────┤
│ {"active":true}                                             │  ← body (optional,
│                                                                │    length told by
│                                                                │    Content-Length or
└─────────────────────────────────────────────────────────┘    chunked encoding)
```

## Where net/http sits in the stack

```
 Your handler code
 (reads req, writes to w)
        ▲
        │  http.Handler interface: ServeHTTP(w, r)
        │
 ┌──────┴───────────────────────────────┐
 │            http.Server               │  parses/serializes HTTP text,
 │  (Serve loop, timeouts, TLS, etc.)   │  manages connections & goroutines
 └──────┬───────────────────────────────┘
        │  net.Listener (Accept() → net.Conn)
        │
 ┌──────┴───────────────────────────────┐
 │              net package             │  raw TCP sockets
 └───────────────────────────────────────┘
        │
      the OS
```

`net/http` is built in layers, and you'll use pieces from every layer as you
go deeper:

- **`net.Listener`** — the raw TCP listening socket. `http.Server` calls
  `Accept()` on one in a loop to get new connections. You rarely touch this
  directly, but `http.ListenAndServe` creates one for you under the hood.
- **`http.Server`** — owns the accept loop. For every accepted connection it
  spawns a goroutine that reads HTTP requests off that connection, parses
  them into `*http.Request` values, and for each one calls your handler's
  `ServeHTTP` method, then writes whatever you wrote to the
  `http.ResponseWriter` back onto the socket as an HTTP response.
- **`http.Handler`** — the one-method interface (`ServeHTTP(w, r)`) that is
  *the* extension point of the entire package. Everything else in
  `net/http` — muxes, middleware, file servers — exists only to produce or
  wrap values that satisfy this interface. Covered in depth in the next doc.

## One goroutine per connection (and why that matters later)

Go's `http.Server` spawns a new goroutine for every accepted TCP connection,
and (for HTTP/1.1 keep-alive) that goroutine serially handles each request
that arrives on that connection before waiting for the next one. Practical
consequences you'll hit later in this course:

- A slow or hanging handler only blocks *that* connection's goroutine, not
  the whole server — but a client that never sends a body, or never reads
  the response, can leak a goroutine indefinitely unless you set timeouts
  (module 09).
- Anything a handler stores in a package-level variable is accessed
  concurrently, from many goroutines, on every request — this is where real
  bugs come from, and why request-scoped data belongs on `context.Context`
  (module 02) or behind a mutex, never in a bare global.
- A panic in one handler goroutine is recovered *per request* by
  `http.Server` (it logs and closes that connection) — it does not crash
  the whole process. Don't rely on that as your error-handling strategy
  though; module 03 covers writing your own recover middleware so panics
  turn into clean 500 responses instead of dropped connections.

Next: `02-handler-interface.md` — the `http.Handler` interface, and how
`http.HandlerFunc` bridges plain functions into it.
