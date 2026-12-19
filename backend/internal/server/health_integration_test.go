package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/alexbukvic2/sz-app/backend/internal/db"
	"github.com/alexbukvic2/sz-app/backend/internal/gen/api"
	dbgen "github.com/alexbukvic2/sz-app/backend/internal/gen/db"
	"github.com/alexbukvic2/sz-app/backend/internal/server"
)

// postgresImage matches deploy/compose.yaml.
const postgresImage = "postgres:18"

func TestHealth(t *testing.T) {
	ctx := context.Background()

	ctr, err := postgres.Run(ctx, postgresImage,
		postgres.WithDatabase("sz"),
		postgres.WithUsername("sz"),
		postgres.WithPassword("sz"),
		postgres.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	url, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}

	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)

	applied, err := db.MigrateUp(ctx, pool)
	if err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	if applied == 0 {
		t.Fatal("migrate up applied no migrations on an empty database")
	}
	if again, err := db.MigrateUp(ctx, pool); err != nil || again != 0 {
		t.Fatalf("second migrate up: applied=%d err=%v, want 0 and no error", again, err)
	}

	srv := httptest.NewServer(server.Handler(server.New(dbgen.New(pool))))
	t.Cleanup(srv.Close)

	t.Run("database up", func(t *testing.T) {
		assertHealth(t, srv.URL, http.StatusOK, api.Health{Status: api.HealthStatusOk, Database: api.HealthDatabaseOk})
	})

	t.Run("database down", func(t *testing.T) {
		stopTimeout := 5 * time.Second
		if err := ctr.Stop(ctx, &stopTimeout); err != nil {
			t.Fatalf("stop postgres: %v", err)
		}
		start := time.Now()
		assertHealth(t, srv.URL, http.StatusServiceUnavailable, api.Health{Status: api.HealthStatusDegraded, Database: api.HealthDatabaseUnavailable})
		if elapsed := time.Since(start); elapsed > server.HealthTimeout+time.Second {
			t.Errorf("health took %s, want about %s at most", elapsed, server.HealthTimeout)
		}
	})
}

func assertHealth(t *testing.T, baseURL string, wantCode int, want api.Health) {
	t.Helper()
	resp, err := http.Get(baseURL + "/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != wantCode {
		t.Errorf("status code = %d, want %d", resp.StatusCode, wantCode)
	}
	var got api.Health
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if got != want {
		t.Errorf("body = %+v, want %+v", got, want)
	}
}
