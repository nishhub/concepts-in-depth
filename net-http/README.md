# net/http Learning Path → Production Go Web Service

This directory is both a `net/http` course and the build-up of one real,
production-shaped Go web application. Each numbered module explains a
concept in depth with diagrams and small standalone runnable examples, then
that concept gets wired into the accumulating app in `app/`. By the end,
`app/` is a complete service you could actually deploy: routed, middleware'd,
templated, backed by Postgres, tested, observable, containerized, and running
on Kubernetes with proper probes.

The primary reference alongside this course is Alex Edwards' book/site
["Let's Go"](https://lets-go.alexedwards.net/) — it is *the* canonical,
production-minded guide to building web applications with `net/http` and is
cited throughout these notes. This course doesn't reproduce it; it builds
original examples that cover the same ground plus the things Let's Go
doesn't reach: Go 1.22+ routing enhancements, `context`, Prometheus metrics,
distributed tracing, Docker, and Kubernetes.

## Why net/http first

Go's standard library HTTP stack (`net/http`) is good enough — and idiomatic
enough — that most production Go services either use it directly or use a
thin router on top of it (chi, gorilla/mux) rather than a heavy framework
like Gin or Echo. Understanding `net/http` itself is what lets you read
*any* Go web codebase, because virtually all of them are built on the same
`http.Handler` interface underneath. This course treats the standard library
as the main event, not a stepping stone to a framework.

## Directory layout

```
learning/net-http/
├── README.md                         ← you are here (roadmap + index)
├── 00-fundamentals/                  ← http.Handler, ServeMux, http.Server, request lifecycle
├── 01-routing/                       ← Go 1.22+ enhanced ServeMux, path params, wildcards, chi
├── 02-requests-responses-context/    ← reading requests, writing responses, context.Context
├── 03-middleware/                    ← the middleware pattern, chaining, common middleware
├── 04-templates-static-files/        ← html/template, embed, serving static assets
├── 05-sessions-auth/                 ← cookies, sessions, auth, CSRF, security headers
├── 06-database/                      ← database/sql, pooling, repository pattern, migrations
├── 07-testing/                       ← httptest, testing handlers/middleware/DB code
├── 08-project-structure/             ← application layout, config, dependency injection
├── 09-production-hardening/          ← graceful shutdown, timeouts, TLS, structured logging
├── 10-observability/                 ← Prometheus metrics, tracing, health/readiness checks
├── 11-deployment-docker-k8s/         ← Dockerfile, k8s manifests, probes, ConfigMaps/Secrets
└── app/                               ← the REAL accumulating service (what you'd deploy)
```

Each `NN-topic/` folder has:
- One or more markdown files explaining the concept in depth, with diagrams.
- A `code/` subfolder of small, standalone, runnable examples — each is its
  own Go module (`go run .` works directly in that folder, no shared state
  with other examples).

`app/` is different: it's a single, continuously-growing Go module. Every
module from 03 onward adds something real to it (middleware in module 03,
templates in module 04, a database layer in module 06, etc.) so that by
module 11 it's a coherent service, not a pile of disconnected snippets.

## How to use this course

1. Read the markdown in a module before touching its `code/` examples — the
   explanation covers *why*, the code covers *how*.
2. Run every example yourself (`cd` into the example dir, `go run .`,
   `curl` it from another terminal). Modify things and break them on
   purpose — e.g., remove a `w.WriteHeader` call and see what changes.
3. After the standalone examples, go implement the module's slice inside
   `app/` yourself before looking at what's there — the notes will tell you
   what to build.

## Status

- [ ] Module 00 — Fundamentals (Handler, ServeMux, Server, request lifecycle)
- [ ] Module 01 — Routing (Go 1.22+ patterns, path params, third-party routers)
- [ ] Module 02 — Requests, responses, and context
- [ ] Module 03 — Middleware
- [ ] Module 04 — Templates and static files
- [ ] Module 05 — Sessions, auth, CSRF
- [ ] Module 06 — Database (database/sql, Postgres)
- [ ] Module 07 — Testing
- [ ] Module 08 — Project structure and configuration
- [ ] Module 09 — Production hardening (graceful shutdown, timeouts, TLS, logging)
- [ ] Module 10 — Observability (metrics, tracing, health checks)
- [ ] Module 11 — Docker + Kubernetes deployment
</content>
