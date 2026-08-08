# 02.1 — Reading requests properly: JSON, forms, multipart, and body limits

Module 00 covered *where* data lives on a request (path/query/body). This
doc covers reading each of those correctly — with the error handling and
safety limits tutorials usually skip, and production code cannot.

## JSON bodies: strict decoding, not the naive version

The naive version, seen constantly in tutorials:

```go
var input struct{ Name string }
json.NewDecoder(r.Body).Decode(&input) // error ignored — don't do this
```

Two real problems: the error is dropped (malformed JSON silently leaves
`input` partially populated), and by default `encoding/json` **silently
ignores unknown fields** — a client typo (`"nmae"` instead of `"name"`)
produces a zero-value field instead of an error, which is a genuinely
confusing bug to chase in production. The fixed version:

```go
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
    r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // cap body at 1MiB

    dec := json.NewDecoder(r.Body)
    dec.DisallowUnknownFields() // typo'd/extra fields become errors, not silent drops

    if err := dec.Decode(dst); err != nil {
        return err
    }
    if dec.More() { // a second JSON value after the first — reject it
        return errors.New("request body must contain only one JSON value")
    }
    return nil
}
```

`http.MaxBytesReader` is the important safety piece that's easy to skip
entirely: without it, a client can send an arbitrarily large body and your
handler will happily buffer all of it into memory via `Decode`, which is a
trivial resource-exhaustion vector. It wraps `r.Body` so that reading past
the limit returns an error instead of continuing to allocate — set this on
*every* handler that reads a body, sized to whatever's reasonable for that
endpoint.

### Distinguishing error types for good client feedback

`json.Decode` returns different concrete error types depending on what went
wrong, and production APIs should turn each into a specific, actionable
`400` message rather than one generic "bad request":

```go
var syntaxErr *json.SyntaxError
var typeErr *json.UnmarshalTypeError

switch {
case errors.As(err, &syntaxErr):
    // malformed JSON at a specific byte offset (syntaxErr.Offset)
case errors.As(err, &typeErr):
    // right shape, wrong type — e.g. a string where a number was expected
    // (typeErr.Field, typeErr.Type tell you exactly which field)
case errors.Is(err, io.EOF):
    // empty body when one was required
case err.Error() == "http: request body too large":
    // MaxBytesReader tripped
case strings.HasPrefix(err.Error(), "json: unknown field "):
    // DisallowUnknownFields tripped — err message contains the field name
}
```

This lives fully worked out in `code/01-parsing-input/main.go` — read it
alongside this list rather than trying to memorize the error types.

## Form data: ParseForm vs PostForm vs multipart

```go
r.ParseForm()       // populates r.Form (query string + urlencoded body merged)
                      //  and r.PostForm (body only)
r.PostForm.Get("x") // body-only value — usually what you want for a POST handler
r.Form.Get("x")      // query-string value would ALSO be found here — can surprise you
```

`r.Form` merging query-string and body values is a common source of subtle
bugs: if a client can control the query string independently of the body
(they always can), and you read from `r.Form` expecting only body data, an
attacker can inject a value via `?x=evil` that your handler treats as if it
came from the trusted form body. **Prefer `r.PostForm` explicitly** in
handlers that only care about submitted form fields, precisely to avoid
this ambiguity.

File uploads use `multipart/form-data` and a different parse call:

```go
r.ParseMultipartForm(10 << 20) // 10 MiB in-memory threshold; larger parts spill to temp files on disk
file, header, err := r.FormFile("upload")
defer file.Close()
// header.Filename, header.Size, header.Header (per-part headers, e.g. Content-Type)
```

`header.Filename` is client-supplied and must never be trusted directly as
a server-side filesystem path (same path-traversal concern as module 01's
`{path...}` wildcard) — generate your own filename/ID server-side and store
the client's filename only as metadata if you need to display it back.

## Run it

```bash
cd 02-requests-responses-context/code/01-parsing-input
go run .

curl -i -X POST http://localhost:4000/json -d '{"name":"Ada","age":36}'
curl -i -X POST http://localhost:4000/json -d '{"name":"Ada","age":"not-a-number"}'   # type error
curl -i -X POST http://localhost:4000/json -d '{"nmae":"Ada"}'                          # unknown field
curl -i -X POST http://localhost:4000/json -d '{"name":"Ada"}{"extra":"value"}'          # trailing data
curl -i -X POST http://localhost:4000/form -d 'name=Ada&age=36'
```

Next: `02-writing-responses.md` — status codes, JSON responses, streaming,
and a consistent error-response shape.
