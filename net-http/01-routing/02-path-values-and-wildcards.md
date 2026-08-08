# 01.2 — Trailing wildcards, and path traversal safety

## {name...} captures the rest of the path

```go
mux.HandleFunc("GET /files/{path...}", func(w http.ResponseWriter, r *http.Request) {
    path := r.PathValue("path") // e.g. "a/b/c.txt" for GET /files/a/b/c.txt
})
```

`{path...}` must be the final element of the pattern, and it captures
everything after that point as a single string — including any `/`
characters. This is exactly what you want for a file-serving route or a
proxy passthrough, but it means **the value is attacker-controlled input
that can contain `../`** if you're not careful, and it's about to become a
filesystem path. This is a real, classic vulnerability class (path
traversal), not a theoretical one — worth internalizing now before module
04 covers serving static files properly.

```
 request:  GET /files/../../etc/passwd
 {path...} captures: "../../etc/passwd"

 if you do:  os.Open(filepath.Join("./uploads", path))
 you get:    ./uploads/../../etc/passwd → escapes the uploads directory
```

The fix is `filepath.Clean` plus an explicit check that the resolved path
still lives under your intended root — never trust a wildcard-captured path
directly in a filesystem call. Module 04 (`04-templates-static-files/`)
shows the safe pattern in full; `http.FileServer` / `http.ServeFile`
actually already clean the path for you and reject traversal attempts, and
you should prefer them to hand-rolled `os.Open` calls for this exact reason
— but you need to know why, not just that "the stdlib handles it."

## Wildcard names must be valid Go-identifier-like tokens, and must be unique per pattern

```go
mux.HandleFunc("GET /users/{id}/orders/{id}", handler) // compile-time-ish panic:
                                                          // duplicate wildcard name "id"
                                                          // in one pattern
```

This panics at registration (same "fail fast at startup" philosophy as the
precedence conflicts from doc 01) — not something you'll discover from a
confused bug report in production.

## {name} does not match across a `/`

A single `{name}` wildcard matches exactly one path segment — it stops at
the next `/`. If you need multiple dynamic segments, write multiple
wildcards:

```go
mux.HandleFunc("GET /orgs/{org}/repos/{repo}", handler)
// GET /orgs/anthropic/repos/claude-code → org="anthropic", repo="claude-code"
```

There's no way to make `{name}` greedy mid-pattern — greediness is only
available via `{name...}`, and only as the last element. If you need
something more flexible mid-path (e.g. an optional segment, or a regex
constraint on a segment), that's exactly the kind of thing that pushes you
toward a third-party router — see the next doc.

## Run it

```bash
cd 01-routing/code/02-wildcards-and-safety
go run .

curl -i "http://localhost:4000/files/a/b/c.txt"
curl -i "http://localhost:4000/files/../../etc/passwd"   # see how it's neutralized
curl -i "http://localhost:4000/orgs/anthropic/repos/claude-code"
```

Next: `03-third-party-routers.md` — chi, side by side with the standard
mux, for when you need more than the above.
