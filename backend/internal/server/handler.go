package server

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/alexbukvic2/sz-app/backend/internal/gen/api"
)

// Handler wires a strict server into a standard net/http handler. Error
// details are logged, never sent to the client.
func Handler(s api.StrictServerInterface) http.Handler {
	strict := api.NewStrictHandlerWithOptions(s, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  badRequest,
		ResponseErrorHandlerFunc: internalError,
	})
	return api.HandlerWithOptions(strict, api.StdHTTPServerOptions{
		ErrorHandlerFunc: badRequest,
	})
}

func badRequest(w http.ResponseWriter, r *http.Request, err error) {
	slog.InfoContext(r.Context(), "bad request", "method", r.Method, "path", r.URL.Path, "error", err)
	writeError(w, http.StatusBadRequest, "invalid request")
}

func internalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	writeError(w, http.StatusInternalServerError, "internal error")
}

func writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
