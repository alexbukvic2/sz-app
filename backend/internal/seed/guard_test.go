package seed_test

import (
	"testing"

	"github.com/alexbukvic2/sz-app/backend/internal/seed"
)

func TestCheckDatabaseURL(t *testing.T) {
	allowed := []string{
		"postgres://sz:sz@localhost:5432/sz?sslmode=disable",
		"postgres://sz:sz@127.0.0.1:5432/sz?sslmode=disable",
		"postgres://sz:sz@[::1]:5432/sz?sslmode=disable",
		"postgresql://sz:sz@LOCALHOST/sz",
		"host=127.0.0.1 port=5432 user=sz dbname=sz",
	}
	for _, u := range allowed {
		if err := seed.CheckDatabaseURL(u); err != nil {
			t.Errorf("CheckDatabaseURL(%q) = %v, want nil", u, err)
		}
	}

	refused := []string{
		"",
		"postgres://sz:sz@db.example.com:5432/sz",
		"postgres://sz:sz@10.0.0.5:5432/sz",
		"postgres://sz:sz@127.0.0.2:5432/sz",
		"postgres://sz:sz@0.0.0.0:5432/sz",
		"postgres://sz:sz@localhost.example.com/sz",
		"postgres://sz:sz@postgres:5432/sz",
		// Every host of a multi-host URL must be local.
		"postgres://sz:sz@localhost:5432,db.example.com:5432/sz",
		"host=db.example.com user=sz dbname=sz",
		"host=/var/run/postgresql user=sz dbname=sz",
		"not a url",
	}
	for _, u := range refused {
		if err := seed.CheckDatabaseURL(u); err == nil {
			t.Errorf("CheckDatabaseURL(%q) = nil, want an error", u)
		}
	}
}

func TestCheckEmulatorHost(t *testing.T) {
	allowed := []string{"127.0.0.1:9099", "localhost:9099", "[::1]:9099", "127.0.0.1:19099"}
	for _, h := range allowed {
		if err := seed.CheckEmulatorHost(h); err != nil {
			t.Errorf("CheckEmulatorHost(%q) = %v, want nil", h, err)
		}
	}

	refused := []string{
		"", // not set: the SDK would talk to the real Firebase
		"9099",
		"127.0.0.1",
		"firebase:9099",
		"10.0.0.5:9099",
		"0.0.0.0:9099",
		"identitytoolkit.googleapis.com:443",
		"http://127.0.0.1:9099",
		"127.0.0.1:notaport",
	}
	for _, h := range refused {
		if err := seed.CheckEmulatorHost(h); err == nil {
			t.Errorf("CheckEmulatorHost(%q) = nil, want an error", h)
		}
	}
}
