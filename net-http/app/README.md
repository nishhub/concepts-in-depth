# linkvault

The capstone project for `learning/net-http`: a small bookmark-saving
service (save a URL, tag it, search your saved links). It's not the point
— what matters is that it's a real service shape, and every course module
from `03-middleware/` onward adds a genuine slice to it rather than a
throwaway snippet. By the time module 11 covers Kubernetes, this is what
gets containerized and deployed.

## What's here so far (module 03 — middleware)

- `cmd/web/main.go` — entry point: builds the `application` struct,
  constructs the mux and `http.Server`, starts listening.
- `cmd/web/routes.go` — route registration, isolated from `main` so it's
  easy to find as routes grow.
- `cmd/web/middleware.go` — `requestID`, `logRequests`, `recoverPanic`,
  `secureHeaders`, chained via `chain()` in `main.go`. See
  `../03-middleware/` for the concepts behind each.
- `cmd/web/handlers.go` — `home` and `healthz`, just enough to prove the
  server and middleware chain work end to end.

Run it:

```bash
cd app
go run ./cmd/web
curl -i http://localhost:4000/
curl -i http://localhost:4000/healthz
```

## What's coming (as later modules land)

- Module 04: HTML templates + a real "list your links" page instead of
  plain text.
- Module 05: user accounts, sessions, login, CSRF protection.
- Module 06: Postgres-backed storage for links/tags via `database/sql`.
- Module 07: tests for all of the above.
- Module 08: the `application` struct grows into a proper
  config-driven, dependency-injected shape.
- Module 09: graceful shutdown, timeouts, structured logging for real.
- Module 10: `/metrics`, tracing, real `/healthz` + `/readyz` semantics.
- Module 11: `Dockerfile` + Kubernetes manifests to actually run this.
