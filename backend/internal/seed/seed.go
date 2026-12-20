// Package seed fills a local environment with known accounts and data, so that
// every feature can be tried out with `make dev`.
//
// Each feature adds its cases as a Scenario at the end of Scenarios. A
// scenario creates data through the same service layer the API uses, never
// with raw SQL, and it is idempotent: it creates only what is missing, never
// deletes, and reports how much it created, so that a second run (`seed
// check`, in CI) can prove it created nothing. Deps grows with the services the
// scenarios need.
//
// The seed is a development tool only: it never ships in the production image,
// and cmd/seed refuses to run unless the database and the Firebase Auth
// Emulator are on this machine (CheckDatabaseURL, CheckEmulatorHost).
package seed

import (
	"context"
	"fmt"
	"log/slog"

	"firebase.google.com/go/v4/auth"
)

// ProjectID is the Firebase project of the local environment. A demo- project
// cannot reach a real Firebase project, and it is fixed here rather than read
// from the environment so that no configuration can change that.
const ProjectID = "demo-sz-app"

// Password is the password of every seed account.
const Password = "lozinka123"

// Account is a seed sign-in account in the Firebase Auth Emulator: a
// technical record, not a Korisnik (the Korisnik is created in the database at
// first sign-in, #3). Its UID is fixed, so the account matches the database
// again after the emulator restarts and forgets it.
type Account struct {
	UID         string
	Email       string
	DisplayName string
}

// Accounts are the seed accounts; README.md says what each one stands for.
// Memberships and roles come with the issues that introduce them.
var Accounts = []Account{
	{"seed-operater", "operater@sz.test", "Operater"},
	{"seed-upravnik", "upravnik@sz.test", "Upravnik"},
	{"seed-upravnik2", "upravnik2@sz.test", "Upravnik 2"},
	{"seed-vlasnik", "vlasnik@sz.test", "Vlasnik"},
	{"seed-suvlasnik", "suvlasnik@sz.test", "Suvlasnik"},
	{"seed-clan", "clan@sz.test", "Član domaćinstva"},
	{"seed-zakupac", "zakupac@sz.test", "Zakupac"},
	{"seed-bezclanstva", "bezclanstva@sz.test", "Bez članstva"},
}

// Deps is what scenarios work with.
type Deps struct {
	Auth *auth.Client
}

// Scenario is one feature's seed data. Run returns how many records it
// created; 0 means everything was already there.
type Scenario struct {
	Name string
	Run  func(ctx context.Context, d Deps) (created int, err error)
}

// Scenarios run in the order listed: a later scenario may use what an earlier
// one created.
var Scenarios = []Scenario{
	{Name: "accounts", Run: createAccounts},
}

// Run runs every scenario in order, stops at the first error, and returns how
// many records were created in all.
func Run(ctx context.Context, d Deps) (created int, err error) {
	for _, s := range Scenarios {
		n, err := s.Run(ctx, d)
		if err != nil {
			return created, fmt.Errorf("scenario %s: %w", s.Name, err)
		}
		slog.InfoContext(ctx, "scenario done", "scenario", s.Name, "created", n)
		created += n
	}
	return created, nil
}

func createAccounts(ctx context.Context, d Deps) (int, error) {
	created := 0
	for _, a := range Accounts {
		_, err := d.Auth.GetUser(ctx, a.UID)
		if err == nil {
			continue
		}
		if !auth.IsUserNotFound(err) {
			return created, fmt.Errorf("get account %s: %w", a.UID, err)
		}
		user := (&auth.UserToCreate{}).
			UID(a.UID).
			Email(a.Email).
			EmailVerified(true).
			Password(Password).
			DisplayName(a.DisplayName)
		if _, err := d.Auth.CreateUser(ctx, user); err != nil {
			return created, fmt.Errorf("create account %s: %w", a.UID, err)
		}
		created++
	}
	return created, nil
}
