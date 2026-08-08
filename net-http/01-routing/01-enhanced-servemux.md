# 01.1 — Go 1.22+ ServeMux: method routing and wildcards

Go 1.22 (released Feb 2024) rewrote `http.ServeMux`'s pattern matching and
added real routing features to the standard library. Before this, the
standard mux could only do prefix/exact path matching — no HTTP methods, no
path parameters — which is why almost every production Go codebase you'll
read that predates 2024 (including the Let's Go book, written pre-1.22)
uses a third-party router like `chi` or `julienschmidt/httprouter` just to
write `GET /users/{id}`. As of 1.22+ (you're on 1.24, so all of this is
available to you), the standard mux covers most of what those routers were
for.

## Pattern syntax

A pattern registered on a `*http.ServeMux` now has this shape:

```
[METHOD ][HOST]/[PATH]

Examples:
  "/about"                      any method, path exactly "/about"
  "GET /about"                   only GET, path exactly "/about"
  "GET /users/{id}"               GET, {id} captures one path segment
  "GET /files/{path...}"          GET, {path...} captures the REST of the path
  "example.com/admin"              only requests with Host: example.com
  "GET example.com/users/{id}"     method + host + wildcard, all combined
```

- **Method prefix** (`GET `, `POST `, etc.) — if present, the pattern only
  matches that method. If a path matches a registered pattern but not the
  method, `ServeMux` responds `405 Method Not Allowed` automatically
  (with an `Allow` header listing the methods that *would* match) — you get
  this for free, no code required, **but only if no less-specific pattern
  would otherwise match the request** (see the callout below — this is a
  real gotcha, not a footnote).
- **`{name}`** — a single-segment wildcard. Matches exactly one `/`-
  delimited path segment, captured under that name.
- **`{name...}`** — a trailing wildcard (must be the last element of the
  pattern). Matches the rest of the path, however many segments,
  including slashes.
- **`{$}`** — a special pattern meaning "match here and nowhere further"
  — the standard `/` pattern (registered with no trailing content) is a
  subtree match that catches *everything* unmatched by anything more
  specific (this hasn't changed since before 1.22, see module 00.4). If
  you want `/` to match **only** the exact empty path and nothing else,
  register `"/{$}"` instead of `"/"`.

## Reading captured values: r.PathValue

```go
mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id") // string — always a string, you parse/validate it
    fmt.Fprintf(w, "user id = %s\n", id)
})
```

`r.PathValue(name)` returns `""` if the name wasn't in the matched pattern —
it never panics, so a typo in the name silently gives you an empty string
rather than an error. Double-check the name matches the pattern exactly
when debugging a route that "isn't getting the ID."

## Precedence: more specific patterns win, registration order doesn't matter

This is the biggest behavioral change from the pre-1.22 mux, and the thing
that trips people up: **you can register overlapping patterns in any
order**, and the mux picks the most specific match, not "whichever was
registered first" or "whichever appears first in matching order."

```go
mux.HandleFunc("GET /users/{id}", getUser)     // registered first
mux.HandleFunc("GET /users/me", getCurrentUser) // registered second — MORE SPECIFIC

// request "GET /users/me" → getCurrentUser (the literal-path pattern wins,
//                             even though /users/{id} was registered first
//                             and would also match)
// request "GET /users/42" → getUser (only {id} matches "42")
```

The rule: a pattern with a literal segment in a position beats a pattern
with a wildcard in that same position, regardless of registration order. If
two patterns are equally specific and both would match the same request,
`ServeMux` panics *at registration time* (not at request time) — Go treats
this as a programming error to catch immediately, not a runtime ambiguity
to silently resolve. You'll see this in the code example: registering two
truly-conflicting equal-specificity patterns crashes the program on
startup with a clear message, which is exactly what you want — better a
crash on `go run` than a route silently shadowed in production.

```
                      specificity increases →

  /users/{id}     ────────────────────────►   /users/me
  (wildcard segment)                          (literal segment)

  request "/users/me" tries both; the literal one wins because it's
  strictly more specific for this exact input.
```

## Gotcha: a bare "/" catch-all silently swallows your 405s

`ServeMux` only returns 405 when it finds a pattern that matches the
request's *path* but not its *method*, **and no less-specific pattern
matches too**. A bare `"/"` (no method prefix) matches *any* method for any
otherwise-unmatched path — so if you register one, as a general fallback
handler, it will happily catch `POST /users/42` too (since
`GET /users/{id}` doesn't match the method, and `"/"` matches everything as
a fallback with no method restriction of its own). You'll get a `200` from
your fallback handler, silently, instead of the `405` you expected:

```go
mux.HandleFunc("GET /users/{id}", getUser) // GET only
mux.HandleFunc("/", home)                    // ANY method, catch-all

// POST /users/42 → does NOT 405. Falls through to home(), 200 OK.
// Because "/" has no method restriction, it's a valid match for POST too,
// and ServeMux only 405s when EVERY matching pattern requires a
// different method than the one used.
```

Fix: give your fallback a method too — `mux.HandleFunc("GET /", home)` —
so it stops being a silent catch-all for every verb. Confirmed by running
both versions side by side in `code/01-enhanced-servemux`; this is exactly
the kind of behavior that's easy to state wrong from memory and worth
re-verifying with `curl` rather than trusting a blog post (including this
one — go run the example).

## Subtree matches still apply — and now interact with wildcards

Recall from module 00: a pattern ending in `/` is a subtree match. This
still applies and composes with the new features:

```go
mux.HandleFunc("GET /static/", serveStatic)         // subtree: /static/anything
mux.HandleFunc("GET /users/{id}/", userSubtree)       // subtree UNDER a wildcard segment
mux.HandleFunc("GET /users/{id}/orders/{oid}", order)  // more specific still
```

## When you still might reach for a third-party router

The standard mux now covers routing for the large majority of services.
Reach for `chi` (the most common idiomatic choice today) when you need:
- **Built-in middleware chaining ergonomics** (`r.Use(...)`, route groups) —
  the standard mux has no concept of middleware or groups; you compose that
  yourself (module 03 shows exactly how, and it's not hard).
- **Regex constraints on path segments**, or more exotic pattern matching
  than the standard library's `{name}` support.
- **Sub-routers mounted at a prefix** with their own middleware stacks,
  common in larger APIs with distinct route groups (public vs admin, say).

`03-third-party-routers.md` in this module shows chi doing exactly this, so
you can compare directly against the standard-mux examples and make an
informed choice per-project rather than defaulting to a framework out of
habit.

## Run it

```bash
cd 01-routing/code/01-enhanced-servemux
go run .

curl -i -X GET  "http://localhost:4000/users/42"
curl -i -X GET  "http://localhost:4000/users/me"
curl -i -X POST "http://localhost:4000/users/42"   # 405, check the Allow header
curl -i -X GET  "http://localhost:4000/files/a/b/c.txt"
curl -i -X GET  "http://localhost:4000/"
curl -i -X GET  "http://localhost:4000/nope"
```

Next: `02-path-values-and-wildcards.md` goes deeper on `{name...}` trailing
wildcards (a common source of confusion around trailing slashes and path
traversal safety), then `03-third-party-routers.md` covers chi.
