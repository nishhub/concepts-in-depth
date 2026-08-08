// 01-parsing-input demonstrates strict JSON decoding (DisallowUnknownFields,
// dec.More(), body size limits) with error-type discrimination, plus form
// parsing via PostForm. Run with `go run .`:
//
//	curl -i -X POST http://localhost:4000/json -d '{"name":"Ada","age":36}'
//	curl -i -X POST http://localhost:4000/json -d '{"name":"Ada","age":"nope"}'
//	curl -i -X POST http://localhost:4000/json -d '{"nmae":"Ada"}'
//	curl -i -X POST http://localhost:4000/json -d '{"name":"Ada"}{"extra":1}'
//	curl -i -X POST http://localhost:4000/form -d 'name=Ada&age=36'
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

type person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

// decodeJSON reads at most 1MiB from r.Body into dst, rejecting unknown
// fields and trailing JSON values. See 02-requests-responses-context/01-reading-requests.md.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("request body must contain only one JSON value")
	}
	return nil
}

// describeJSONError turns a decode error into a specific, client-facing message.
func describeJSONError(err error) string {
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError

	switch {
	case errors.As(err, &syntaxErr):
		return fmt.Sprintf("malformed JSON at byte offset %d", syntaxErr.Offset)
	case errors.As(err, &typeErr):
		return fmt.Sprintf("field %q must be of type %s", typeErr.Field, typeErr.Type)
	case errors.Is(err, io.EOF):
		return "request body must not be empty"
	case err.Error() == "http: request body too large":
		return "request body too large (max 1MiB)"
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		return "request body contains an unknown field: " + strings.TrimPrefix(err.Error(), "json: unknown field ")
	case err.Error() == "request body must contain only one JSON value":
		return err.Error()
	default:
		return "invalid request body"
	}
}

func jsonHandler(w http.ResponseWriter, r *http.Request) {
	var p person
	if err := decodeJSON(w, r, &p); err != nil {
		http.Error(w, describeJSONError(err), http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, "parsed: %+v\n", p)
}

func formHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "could not parse form: "+err.Error(), http.StatusBadRequest)
		return
	}
	// PostForm, not Form: only body-submitted fields, not query-string values too.
	name := r.PostForm.Get("name")
	age := r.PostForm.Get("age")
	fmt.Fprintf(w, "name=%q age=%q\n", name, age)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /json", jsonHandler)
	mux.HandleFunc("POST /form", formHandler)

	log.Println("starting server on :4000")
	log.Fatal(http.ListenAndServe(":4000", mux))
}
