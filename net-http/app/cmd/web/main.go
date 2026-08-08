// Command web is the linkvault HTTP server. See ../../README.md for what
// this project is and which course module added what.
package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"
)

// application holds shared dependencies for handlers, following the
// pattern from 00-fundamentals/02-handler-interface.md: handler methods on
// this struct get access to everything here without a global variable.
// Grows in later modules (template cache, session manager, *sql.DB, config).
type application struct {
	logger *slog.Logger
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	app := &application{
		logger: logger,
	}

	server := &http.Server{
		Addr:         ":4000",
		Handler:      app.routes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		ErrorLog:     slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	logger.Info("starting server", "addr", server.Addr)
	err := server.ListenAndServe()
	logger.Error("server stopped", "error", err)
	os.Exit(1)
}
