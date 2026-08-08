// 04-request-anatomy dumps everything interesting about an incoming
// request back as the response body, so you can throw different requests
// at it with curl and see exactly how they parse. Run with `go run .`:
//
//	curl -i "http://localhost:4000/echo?name=Ada&active=true&active=false"
//	curl -i -X POST http://localhost:4000/echo -d '{"hello":"world"}'
//	curl -i -H "X-Custom: test-value" http://localhost:4000/echo
//	curl -i http://localhost:4000/echo/anything/goes/here
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"strings"
)

func echo(w http.ResponseWriter, r *http.Request) {
	var b strings.Builder

	fmt.Fprintf(&b, "Method:      %s\n", r.Method)
	fmt.Fprintf(&b, "URL.Path:    %s\n", r.URL.Path)
	fmt.Fprintf(&b, "URL.RawQuery: %s\n", r.URL.RawQuery)
	fmt.Fprintf(&b, "Host:        %s\n", r.Host)
	fmt.Fprintf(&b, "RemoteAddr:  %s\n", r.RemoteAddr)
	fmt.Fprintf(&b, "Proto:       %s\n", r.Proto)

	fmt.Fprintln(&b, "\nParsed query values:")
	q := r.URL.Query()
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "  %s = %v\n", k, q[k]) // q[k] is []string — a key can repeat
	}

	fmt.Fprintln(&b, "\nHeaders:")
	headerKeys := make([]string, 0, len(r.Header))
	for k := range r.Header {
		headerKeys = append(headerKeys, k)
	}
	sort.Strings(headerKeys)
	for _, k := range headerKeys {
		fmt.Fprintf(&b, "  %s: %s\n", k, r.Header.Get(k))
	}

	if r.ContentLength > 0 {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "failed to read body: "+err.Error(), http.StatusBadRequest)
			return
		}
		fmt.Fprintf(&b, "\nBody (%d bytes):\n  %s\n", len(body), body)
	} else {
		fmt.Fprintln(&b, "\nBody: (empty)")
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, b.String())
}

func main() {
	mux := http.NewServeMux()
	// Trailing slash => subtree match: /echo, /echo/anything, /echo/a/b/c
	// all land here. See 00-fundamentals/04-request-response-lifecycle.md.
	mux.HandleFunc("/echo/", echo)
	mux.HandleFunc("/echo", echo)

	log.Println("starting server on :4000")
	log.Fatal(http.ListenAndServe(":4000", mux))
}
