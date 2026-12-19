// Command server runs the sz-app HTTP API, or applies database migrations.
//
//	server                 start the HTTP server
//	server migrate up      apply pending migrations
//	server migrate status  list migrations and their state
//
// Configuration comes from the environment only: DATABASE_URL (required),
// PORT (default 8080) and LOG_LEVEL (debug, info, warn or error; default
// info). An unknown LOG_LEVEL stops the server before it starts.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alexbukvic2/sz-app/backend/internal/db"
	dbgen "github.com/alexbukvic2/sz-app/backend/internal/gen/db"
	"github.com/alexbukvic2/sz-app/backend/internal/logging"
	"github.com/alexbukvic2/sz-app/backend/internal/server"
)

const usage = "usage: server [migrate up|migrate status]"

func main() {
	level, err := logging.ParseLevel(os.Getenv("LOG_LEVEL"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	slog.SetDefault(slog.New(logging.NewHandler(os.Stdout, level)))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args[1:]); err != nil {
		slog.Error("exiting", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return errors.New("DATABASE_URL is not set")
	}

	switch {
	case len(args) == 0:
		return serve(ctx, dbURL)
	case len(args) == 2 && args[0] == "migrate":
		return migrate(ctx, dbURL, args[1])
	default:
		return errors.New(usage)
	}
}

func migrate(ctx context.Context, dbURL, cmd string) error {
	pool, err := db.Connect(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	switch cmd {
	case "up":
		n, err := db.MigrateUp(ctx, pool)
		if err != nil {
			return err
		}
		slog.Info("migrations applied", "count", n)
	case "status":
		statuses, err := db.MigrationStatus(ctx, pool)
		if err != nil {
			return err
		}
		for _, s := range statuses {
			fmt.Printf("%-8s %s\n", s.State, s.Source.Path)
		}
	default:
		return errors.New(usage)
	}
	return nil
}

func serve(ctx context.Context, dbURL string) error {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// The server starts even when the database is down: /health then reports
	// 503 instead of the process exiting in a restart loop.
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("open pool: %w", err)
	}
	defer pool.Close()

	srv := &http.Server{
		Addr:              net.JoinHostPort("", port),
		Handler:           logging.Requests(slog.Default(), server.Handler(server.New(dbgen.New(pool)))),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", srv.Addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	slog.Info("shutting down")
	return srv.Shutdown(shutdownCtx)
}
