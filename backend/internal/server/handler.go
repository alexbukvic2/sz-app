package server

import (
	"net/http"

	"github.com/alexbukvic2/sz-app/backend/internal/gen/api"
)

// Handler wires the strict server into a standard net/http handler.
func Handler(s *Server) http.Handler {
	return api.HandlerFromMux(api.NewStrictHandler(s, nil), http.NewServeMux())
}
