package server

import (
	"encoding/json"
	"errors"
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

// badRequest logs a short reason (error kind and parameter name) that cannot
// contain the values the client sent. The full error text may contain them,
// so it is logged only at debug level, which is off in production.
func badRequest(w http.ResponseWriter, r *http.Request, err error) {
	slog.InfoContext(r.Context(), "bad request", shortReason(err)...)
	slog.DebugContext(r.Context(), "bad request detail", "error", err)
	writeError(w, http.StatusBadRequest, "invalid request")
}

// shortReason names what was wrong without the request's values.
func shortReason(err error) []any {
	var (
		required    *api.RequiredParamError
		header      *api.RequiredHeaderError
		format      *api.InvalidParamFormatError
		unmarshal   *api.UnmarshalingParamError
		tooMany     *api.TooManyValuesForParamError
		cookie      *api.UnescapedCookieParamError
		kind, param string
	)
	switch {
	case errors.As(err, &required):
		kind, param = "required parameter missing", required.ParamName
	case errors.As(err, &header):
		kind, param = "required header missing", header.ParamName
	case errors.As(err, &format):
		kind, param = "invalid parameter format", format.ParamName
	case errors.As(err, &unmarshal):
		kind, param = "invalid parameter value", unmarshal.ParamName
	case errors.As(err, &tooMany):
		kind, param = "too many parameter values", tooMany.ParamName
	case errors.As(err, &cookie):
		kind, param = "invalid cookie", cookie.ParamName
	default:
		// Strict handler errors (e.g. JSON body decoding).
		kind = "invalid request"
	}
	if param == "" {
		return []any{"reason", kind}
	}
	return []any{"reason", kind, "param", param}
}

func internalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "request failed", "error", err)
	writeError(w, http.StatusInternalServerError, "internal error")
}

func writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
