# 00.4 — Anatomy of *http.Request, and a first look at ServeMux matching

## The fields you'll use constantly

```go
func handler(w http.ResponseWriter, r *http.Request) {
    r.Method              // "GET", "POST", "PUT", "DELETE", ...
    r.URL.Path            // "/users/42"        (no query string)
    r.URL.RawQuery         // "active=true"      (raw, undecoded)
    r.URL.Query()          // url.Values — parsed map, .Get("active") == "true"
    r.Header.Get("Accept") // header lookup, case-insensitive
    r.Host                 // "example.com"
    r.RemoteAddr            // "203.0.113.7:54321" — client IP:port (see note below)
    r.Context()              // context.Context — module 02
    r.Body                  // io.ReadCloser — the request body, read once
}
```

`r.RemoteAddr` is the address of the *direct* TCP peer. If your service sits
behind a load balancer or reverse proxy (which in production, on Kubernetes,
it almost always does — module 11), `RemoteAddr` is the proxy's address, not
the real client's. The real client IP arrives in the `X-Forwarded-For`
header instead, set by the proxy — trusting it blindly is itself a spoofing
risk, which module 09 covers when discussing what to actually log.

## Query parameters vs path segments vs body — three different places data comes from

A single request can carry data in three distinct places, and beginners
often reach for the wrong one:

```
POST /users/42/orders?notify=true HTTP/1.1
Content-Type: application/json

{"item": "widget", "qty": 3}
```

- **Path segment** (`42`) — identifies *which resource*. In Go 1.22+ you
  extract this with `r.PathValue("id")` after registering a pattern like
  `/users/{id}/orders` (full detail in module 01).
- **Query parameter** (`notify=true`) — optional modifiers, filters,
  pagination (`?page=2&limit=20`). Read via `r.URL.Query().Get("notify")`.
  Always a string — you parse it yourself (`strconv.Atoi`, etc.) and it's
  always attacker-controlled input, so validate it.
- **Body** (`{"item": "widget", "qty": 3}`) — the payload itself, typically
  for POST/PUT/PATCH. Read via `r.Body` (an `io.ReadCloser`) or decoded
  directly with `json.NewDecoder(r.Body).Decode(&dst)`. Covered fully with
  error handling in module 02.

Rule of thumb: path = *identity*, query = *modifiers*, body = *payload*.
Mixing these up (e.g. putting a resource ID in the query string, or
filters in the path) works but reads as non-idiomatic REST and confuses
anyone reading your routes.

## ServeMux, previewed

You've seen `mux.HandleFunc(pattern, handler)` already; here's the part that
actually matters and that module 01 goes deep on: **how a pattern is matched
against an incoming path**, because Go 1.22 changed this significantly.

```
 mux.HandleFunc("/users/", handler)   // trailing slash = subtree match
 mux.HandleFunc("/healthz", handler)  // no trailing slash = exact match only

 request "/users/42"    → matches "/users/" (subtree)
 request "/users"       → does NOT match "/users/" (no trailing slash) —
                            actually gets redirected to "/users/" via 301
 request "/healthz"     → matches "/healthz" exactly
 request "/healthz/"    → does NOT match "/healthz" — 404
```

Before Go 1.22, this subtree/exact distinction was *all* `ServeMux` could
do — no path parameters, no per-method routing, and everyone reached for a
third-party router (chi, gorilla/mux) just to write `GET /users/{id}`. Since
Go 1.22, the standard mux supports method-prefixed patterns and `{wildcard}`
segments natively:

```go
mux.HandleFunc("GET /users/{id}", getUser)
mux.HandleFunc("POST /users", createUser)
mux.HandleFunc("DELETE /users/{id}", deleteUser)
```

This is a big enough change, with enough sharp edges (precedence rules
between `{id}` and more specific literal patterns, the `{$}` end-of-path
marker, wildcards), that it gets its own module. For module 00, the
takeaway is just: a mux's job is *pattern → handler* dispatch, and the
matching rules are more subtle than they look.

## Run it

`code/04-request-anatomy/main.go` is a single handler registered on several
paths that dumps everything interesting about the incoming request —
method, path, raw query, parsed query values, every header, remote addr,
and body (if any) — as its response. Run it and throw different requests at
it to build intuition:

```bash
cd 00-fundamentals/code/04-request-anatomy
go run .

curl -i "http://localhost:4000/echo?name=Ada&active=true"
curl -i -X POST http://localhost:4000/echo -d '{"hello":"world"}'
curl -i -H "X-Custom: test-value" http://localhost:4000/echo
```

Read the output next to the request you sent until the mapping from "what I
typed in curl" to "what shows up on `r`" is automatic. That intuition is the
actual foundation this whole course builds on.

## Module 00 summary

- HTTP is text over TCP; `net/http` parses/writes that text for you.
- `http.Handler` (one method, `ServeHTTP`) is the universal extension point.
- `http.HandlerFunc` adapts a plain function into a `Handler`.
- Real handlers are methods on a struct holding dependencies (db, logger),
  not bare functions with globals.
- Always construct your own `http.NewServeMux()` and `&http.Server{}` —
  never rely on `http.DefaultServeMux` / package-level `http.HandleFunc` in
  real code.
- `*http.Request` gives you method, path, query, headers, body, context —
  know which of path/query/body a given piece of data belongs in.

Next: Module 01 (`01-routing/`) — Go 1.22+ ServeMux patterns in full,
wildcards, precedence rules, and when to reach for chi instead.
