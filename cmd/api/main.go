// Package main wires up and runs the witter API server.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/0xengr/witter/internal/platform/postgres"
	"github.com/0xengr/witter/internal/posts"
	"github.com/0xengr/witter/internal/users"
)

func main() {
	// Structured JSON logs keep output parseable in container environments.
	level := new(slog.LevelVar)
	level.Set(logLevel())
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})))
	if err := run(); err != nil {
		slog.Error("witter stopped", "error", err)
		os.Exit(1)
	}
}

// logLevel reads LOG_LEVEL (debug, info, warn, error) with info as the default.
func logLevel() slog.Level {
	level := slog.LevelInfo
	if value := os.Getenv("LOG_LEVEL"); value != "" {
		if err := level.UnmarshalText([]byte(value)); err != nil {
			slog.Warn("invalid LOG_LEVEL, using info", "value", value, "error", err)
		}
	}
	return level
}

// run sets up dependencies and blocks until the server stops or a shutdown
// signal arrives. Keeping it separate from main makes error handling and
// deferred cleanup work cleanly.
func run() error {
	// Cancel this context on SIGINT/SIGTERM to trigger graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Fail fast on missing configuration.
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is required")
	}

	// Default to a local dev port when ADDR isn't set.
	addr := cmp.Or(os.Getenv("ADDR"), ":8081")

	pool, err := postgres.Connect(ctx, url)
	if err != nil {
		return fmt.Errorf("connect to postgres: %w", err)
	}
	// The pool is shared by handlers, so close it only after the server exits.
	defer pool.Close()

	// Bring the schema up to date before serving any requests.
	if err := postgres.Migrate(url); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	// Register routes on the mux as the API grows.
	mux := http.NewServeMux()
	u := users.New(pool)
	p := posts.New(pool)

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("POST /users", u.Create)
	mux.HandleFunc("POST /posts", u.Auth(p.Create))
	mux.HandleFunc("GET /users/{handle}/posts", p.List)

	// Timeouts bound slow clients and prevent slowloris-style resource use.
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       time.Minute,
	}

	// Buffered so the server goroutine can report its exit without blocking.
	errChannel := make(chan error, 1)
	go func() {
		errChannel <- srv.ListenAndServe()
	}()
	slog.Info("listening", "addr", addr)

	// Stop on either a fatal server error or a shutdown signal.
	select {
	case err := <-errChannel:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	slog.Info("shutting down")

	// Shutdown waits for in-flight requests, with a hard deadline.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		_ = srv.Close() // force-close connections still open past the deadline
		return fmt.Errorf("shut down server: %w", err)
	}

	// Wait for the listener goroutine so the pool isn't closed while it exits.
	select {
	case err := <-errChannel:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("server stopped: %w", err)
		}
	case <-shutdownCtx.Done():
		return fmt.Errorf("wait for server: %w", shutdownCtx.Err())
	}
	return nil
}
