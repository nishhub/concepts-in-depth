# 01.3 — Third-party routers: chi, and when to reach for one

## The comparison that matters

| Need                                        | Standard `http.ServeMux` (1.22+) | `chi` |
|----------------------------------------------|:---------------------------------:|:-----:|
| Method-based routing (`GET /x`, `POST /x`)    | ✅                                 | ✅    |
| Path wildcards (`{id}`)                       | ✅                                 | ✅    |
| Trailing wildcards (`{path...}`)               | ✅                                 | ✅ (`/*`) |
| Built-in middleware chaining (`Use`)            | ❌ (compose by hand, module 03)   | ✅    |
| Route groups / sub-routers with own middleware  | ❌                                | ✅    |
| Regex-constrained path segments                | ❌                                | ✅    |
| Returns `http.Handler` (drop-in anywhere)         | ✅ (it's the thing everything expects) | ✅ |
| Extra dependency to vet/update                   | none — stdlib                     | one small, stable, widely-used module |

`chi`'s router itself implements `http.Handler`, so it's a drop-in
replacement for `http.ServeMux` as your top-level `Handler` — nothing else
in this course changes if you swap one for the other. That compatibility is
exactly *because* everything is built on the same `http.Handler` interface
from module 00 — this is the payoff of understanding that interface deeply
rather than learning a framework's API surface.

## chi side by side with the standard mux

Standard mux (module 01, doc 01):

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /users/{id}", getUser)
mux.HandleFunc("POST /users", createUser)
```

The equivalent in chi:

```go
r := chi.NewRouter()
r.Get("/users/{id}", getUser)
r.Post("/users", createUser)
```

Almost identical for this simple case — chi's `{id}` wildcard syntax is
literally where the standard library borrowed the notation from. The
difference shows up once you need middleware groups or nesting:

```go
r := chi.NewRouter()
r.Use(loggingMiddleware)          // applies to everything below

r.Get("/health", healthCheck)      // public, no auth

r.Route("/admin", func(r chi.Router) {
    r.Use(requireAuth)             // ONLY applies inside this group
    r.Get("/users", listUsers)
    r.Delete("/users/{id}", deleteUser)
})
```

With the standard mux you'd write the equivalent by wrapping handlers (or
groups of `mux.Handle` calls) with your own middleware functions manually —
entirely possible and shown in full in module 03, just more manual for
deeply nested route groups with different middleware stacks per group.

## Reading r.PathValue vs chi.URLParam

One real gotcha when mixing chi with standard-library-style code: chi
predates Go 1.22's `r.PathValue`, so **chi's own wildcard values are read
with `chi.URLParam(r, "id")`, not `r.PathValue("id")`** — they're separate
mechanisms that happen to use similar `{name}` syntax. As of recent chi
versions this has been reconciled somewhat, but don't assume — check which
one a given chi version populates. This is exactly the kind of detail that
wastes an hour if you assume framework code behaves like stdlib code just
because the syntax looks the same.

## Recommendation for this course, and for your own projects

Given the standard mux now covers routing + method dispatch + wildcards,
and module 03 shows middleware chaining is genuinely easy to hand-roll, the
`app/` project in this course **uses the standard library mux throughout**
— the goal is depth on `net/http` itself. Reach for chi in your own
production projects when route-group-scoped middleware or deep nesting
would otherwise mean a lot of repetitive manual wrapping — it's a thin,
well-regarded library, not a heavy framework, and choosing it doesn't cost
you the `http.Handler`-based mental model this course builds.

## Run it

```bash
cd 01-routing/code/03-chi-router
go run .

curl -i http://localhost:4000/health
curl -i http://localhost:4000/admin/users            # 401 — no auth header
curl -i -H "Authorization: Bearer secret" http://localhost:4000/admin/users
```

## Module 01 summary

- Go 1.22+ `ServeMux` supports `METHOD /path/{wildcard}` and `{trailing...}`
  natively — most services don't need a router dependency anymore.
- More specific patterns win regardless of registration order; genuinely
  ambiguous patterns panic at startup, not at request time.
- Wildcard-captured path segments are attacker-controlled strings — never
  feed them into filesystem calls without cleaning/validating.
- Reach for chi when you need middleware-scoped route groups or regex path
  constraints; its router is still just an `http.Handler` underneath.

Next: Module 02 (`02-requests-responses-context/`) — reading bodies (JSON,
forms, multipart) properly, writing responses correctly (status codes,
JSON, streaming, errors), and `context.Context` for cancellation and
request-scoped values.
