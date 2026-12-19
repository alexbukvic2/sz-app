// Command seed fills the local environment with the seed accounts and data
// (internal/seed). It is a development tool and never ships in the
// production image.
//
//	seed         create whatever is missing; never deletes (idempotent)
//	seed reset   delete every account in the emulator, empty every table
//	             except goose's version table, then seed
//	seed check   seed, and fail if anything was missing: run after a first
//	             seed, it proves the scenarios are idempotent (make ci-seed)
//
// It needs DATABASE_URL and FIREBASE_AUTH_EMULATOR_HOST, and refuses to run
// unless both point at this machine.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"

	"github.com/alexbukvic2/sz-app/backend/internal/db"
	"github.com/alexbukvic2/sz-app/backend/internal/seed"
)

const usage = "usage: seed [reset|check]"

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args[1:]); err != nil {
		slog.Error("seed failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	mode := ""
	switch {
	case len(args) == 0:
	case len(args) == 1 && (args[0] == "reset" || args[0] == "check"):
		mode = args[0]
	default:
		return errors.New(usage)
	}

	dbURL := os.Getenv("DATABASE_URL")
	if err := seed.CheckDatabaseURL(dbURL); err != nil {
		return err
	}
	if err := seed.CheckEmulatorHost(os.Getenv("FIREBASE_AUTH_EMULATOR_HOST")); err != nil {
		return err
	}

	pool, err := db.Connect(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	authClient, err := newAuthClient(ctx)
	if err != nil {
		return err
	}

	if mode == "reset" {
		if err := seed.ResetAuth(ctx, authClient); err != nil {
			return err
		}
		if err := seed.ResetDatabase(ctx, pool); err != nil {
			return err
		}
		slog.InfoContext(ctx, "reset done")
	}
	created, err := seed.Run(ctx, seed.Deps{Auth: authClient})
	if err != nil {
		return err
	}
	if mode == "check" && created > 0 {
		return fmt.Errorf("seed is not idempotent: a second run created %d records", created)
	}
	slog.InfoContext(ctx, "seed done", "created", created)
	return nil
}

// newAuthClient connects to the Firebase Auth Emulator. The SDK goes to the
// emulator because FIREBASE_AUTH_EMULATOR_HOST is set (checked in run); it
// loads no credentials, so it could not act on a real project anyway.
func newAuthClient(ctx context.Context) (*auth.Client, error) {
	app, err := firebase.NewApp(ctx, &firebase.Config{ProjectID: seed.ProjectID}, option.WithoutAuthentication())
	if err != nil {
		return nil, fmt.Errorf("firebase app: %w", err)
	}
	client, err := app.Auth(ctx)
	if err != nil {
		return nil, fmt.Errorf("firebase auth: %w", err)
	}
	return client, nil
}
