package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alexbukvic2/sz-app/backend/internal/gen/api"
)

const secret = `pq: duplicate key value violates unique constraint "posebni_deo_pkey"`

type failingServer struct{}

func (failingServer) GetHealth(context.Context, api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	return nil, errors.New(secret)
}

func TestHandlerHidesInternalErrors(t *testing.T) {
	rec := httptest.NewRecorder()
	Handler(failingServer{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status code = %d, want 500", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	body := rec.Body.String()
	if strings.Contains(body, "posebni_deo") || strings.Contains(body, "constraint") {
		t.Errorf("body leaks the internal error: %s", body)
	}
	if !strings.Contains(body, `"internal error"`) {
		t.Errorf("body = %s, want a generic internal error", body)
	}
}
