// Package server implements the handlers of the generated strict server.
package server

import (
	"context"
	"time"

	"github.com/alexbukvic2/sz-app/backend/internal/gen/api"
)

// HealthTimeout bounds the database check behind GET /health.
const HealthTimeout = time.Second

// Pinger is the database check that GET /health runs.
type Pinger interface {
	Ping(ctx context.Context) (int32, error)
}

// Server implements api.StrictServerInterface.
type Server struct {
	db Pinger
}

var _ api.StrictServerInterface = (*Server)(nil)

func New(db Pinger) *Server {
	return &Server{db: db}
}

func (s *Server) GetHealth(ctx context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, HealthTimeout)
	defer cancel()
	if _, err := s.db.Ping(ctx); err != nil {
		return api.GetHealth503JSONResponse{Status: api.HealthStatusDegraded, Database: api.HealthDatabaseUnavailable}, nil
	}
	return api.GetHealth200JSONResponse{Status: api.HealthStatusOk, Database: api.HealthDatabaseOk}, nil
}
