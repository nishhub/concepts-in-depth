package main

import (
	"fmt"
	"net/http"
)

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "linkvault — save and tag your links (module 04 adds real templates here)")
}

func (app *application) healthz(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok\n"))
}
