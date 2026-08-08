# 02.2 — Writing responses: status codes, JSON, streaming, consistent errors

## The three-part discipline, restated from module 00

Every response follows: set headers → call `WriteHeader` (explicit or
implicit) → write body bytes. Get this sequence backwards and headers
silently fail to apply — no error, no panic, just a response that doesn't
have the header you thought it would.

## Writing JSON responses correctly

```go
func writeJSON(w http.ResponseWriter, status int, data any) error {
    js, err := json.Marshal(data)
    if err != nil {
        return err
    }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    _, err = w.Write(js)
    return err
}
```

The ordering matters here specifically: `json.Marshal` **before**
`w.WriteHeader`. If you marshal after writing the header/starting the body
and marshaling fails, you've already committed a `200` (or whatever status)
to the client and can't take it back — you'd end up sending a broken
partial body with a success status code. Doing the fallible work first,
before writing anything, means an error only ever results in your error
handler running cleanly.

There's a second, more scalable option:
`json.NewEncoder(w).Encode(data)` writes directly to the response without
building an intermediate `[]byte` — better for large payloads — but it has
the *opposite* problem: it can fail *after* starting to write, because
encoding streams as it goes. For most handler-sized JSON payloads,
marshal-then-write is worth the small extra allocation for the error
safety; reach for the streaming encoder when the payload is large enough
that buffering it fully is itself the concern (e.g. exporting thousands of
rows).

## A consistent error envelope

Tutorials often reach for `http.Error(w, msg, code)`, which is fine for
plain-text errors but inconsistent with a JSON API. Production APIs settle
on one error shape and use it everywhere:

```go
type errorResponse struct {
    Error string `json:"error"`
}

func writeError(w http.ResponseWriter, status int, message string) {
    writeJSON(w, status, errorResponse{Error: message})
}

// usage:
writeError(w, http.StatusBadRequest, "name is required")
writeError(w, http.StatusNotFound, "user not found")
```

This matters more than it looks: an API client written against your service
should be able to write **one** error-parsing code path, not branch on
whether a given endpoint returns plain text or JSON on failure. Decide the
shape once (module 08 puts this into the shared `application` helpers,
alongside a `serverError` helper that logs the real error but returns a
generic message to the client — never leak internal error text like SQL
messages or file paths to callers).

## Status codes: the ones you'll actually use

| Code | Meaning | When |
|---|---|---|
| 200 OK | success, has a body | default success case |
| 201 Created | success, resource created | POST that creates something — pair with a `Location` header |
| 204 No Content | success, no body | DELETE, or an update with nothing to return |
| 400 Bad Request | client sent malformed/invalid data | failed validation, bad JSON |
| 401 Unauthorized | no/invalid credentials | missing or bad auth token |
| 403 Forbidden | authenticated but not allowed | valid user, insufficient permission |
| 404 Not Found | resource doesn't exist | bad ID, wrong path |
| 405 Method Not Allowed | wrong HTTP verb | handled automatically by the 1.22+ mux, module 01 |
| 409 Conflict | request conflicts with current state | duplicate unique field, version mismatch |
| 422 Unprocessable Entity | well-formed but semantically invalid | passes JSON parsing, fails business validation (some APIs use 400 for this instead — pick one convention and stay consistent) |
| 500 Internal Server Error | your bug, not the client's | unexpected panics/errors — never expose the details |

## Streaming a response

`http.ResponseWriter` implements `io.Writer`, so anything that writes to an
`io.Writer` works directly against it, and for large or slow-to-produce
responses you often want to flush incrementally rather than buffer
everything first:

```go
func stream(w http.ResponseWriter, r *http.Request) {
    flusher, ok := w.(http.Flusher) // not all ResponseWriters support flushing
    w.Header().Set("Content-Type", "text/event-stream")
    for i := 0; i < 5; i++ {
        fmt.Fprintf(w, "data: chunk %d\n\n", i)
        if ok {
            flusher.Flush() // push buffered bytes to the client now, don't wait
        }
        time.Sleep(500 * time.Millisecond)
    }
}
```

`http.Flusher` is an *optional* interface — `ResponseWriter` doesn't
guarantee it, so the type assertion `w.(http.Flusher)` can fail (e.g. under
some middleware wrappers that don't forward it — a real gotcha covered in
module 03 when we wrap `ResponseWriter` for logging). Always check `ok`.

## Run it

```bash
cd 02-requests-responses-context/code/02-writing-output
go run .

curl -i http://localhost:4000/user/42
curl -i http://localhost:4000/user/999      # 404 via the error envelope
curl -i http://localhost:4000/stream         # watch it arrive in chunks, not all at once
```

Next: `03-context.md` — `context.Context`, request-scoped values, and
cancellation.
