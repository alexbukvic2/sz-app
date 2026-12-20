package seed

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// CheckDatabaseURL refuses any database that is not on this machine: every
// host pgx would connect to must be localhost, 127.0.0.1 or ::1. Seed and
// seed-reset write and truncate, so they must never reach a shared database.
func CheckDatabaseURL(url string) error {
	if url == "" {
		return errors.New("DATABASE_URL is not set")
	}
	cfg, err := pgconn.ParseConfig(url)
	if err != nil {
		return fmt.Errorf("DATABASE_URL cannot be parsed: %w", err)
	}
	hosts := []string{cfg.Host}
	for _, fb := range cfg.Fallbacks {
		hosts = append(hosts, fb.Host)
	}
	for _, h := range hosts {
		if !isLocalHost(h) {
			return fmt.Errorf("refusing to seed: DATABASE_URL host %q is not localhost, 127.0.0.1 or ::1", h)
		}
	}
	return nil
}

// CheckEmulatorHost requires FIREBASE_AUTH_EMULATOR_HOST to be set to a
// loopback host:port. Without it the Firebase SDK talks to the real Firebase.
func CheckEmulatorHost(hostport string) error {
	if hostport == "" {
		return errors.New("refusing to seed: FIREBASE_AUTH_EMULATOR_HOST is not set")
	}
	host, port, err := net.SplitHostPort(hostport)
	if err != nil {
		return fmt.Errorf("refusing to seed: FIREBASE_AUTH_EMULATOR_HOST %q is not host:port", hostport)
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("refusing to seed: FIREBASE_AUTH_EMULATOR_HOST %q has no valid port", hostport)
	}
	if !isLocalHost(host) {
		return fmt.Errorf("refusing to seed: FIREBASE_AUTH_EMULATOR_HOST host %q is not localhost, 127.0.0.1 or ::1", host)
	}
	return nil
}

func isLocalHost(h string) bool {
	switch strings.ToLower(h) {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return false
}
