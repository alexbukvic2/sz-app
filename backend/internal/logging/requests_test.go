package logging_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/alexbukvic2/sz-app/backend/internal/logging"
)

// serve sends req through the request log in front of a handler that answers
// with status, and returns the response and every log line written.
func serve(t *testing.T, req *http.Request, status int) (*httptest.ResponseRecorder, []map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	logger := slog.New(logging.NewHandler(&buf, slog.LevelDebug))
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.InfoContext(r.Context(), "inside handler")
		w.WriteHeader(status)
	})
	rec := httptest.NewRecorder()
	logging.Requests(logger, next).ServeHTTP(rec, req)
	return rec, lines(t, &buf)
}

func lines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	dec := json.NewDecoder(buf)
	for dec.More() {
		var line map[string]any
		if err := dec.Decode(&line); err != nil {
			t.Fatalf("log is not JSON lines: %v", err)
		}
		out = append(out, line)
	}
	return out
}

func TestRequestsLogsOneLinePerRequest(t *testing.T) {
	rec, logs := serve(t, httptest.NewRequest(http.MethodPost, "/sz", nil), http.StatusCreated)

	if len(logs) != 2 {
		t.Fatalf("got %d log lines, want 2 (handler + request): %v", len(logs), logs)
	}
	id := rec.Header().Get("X-Request-ID")
	if id == "" {
		t.Fatal("response has no X-Request-ID")
	}
	for _, l := range logs {
		if l["request_id"] != id {
			t.Errorf("log line %v has request_id %v, want %q", l["msg"], l["request_id"], id)
		}
	}
	req := logs[1]
	if req["method"] != "POST" || req["path"] != "/sz" || req["status"] != float64(201) {
		t.Errorf("request line = %v, want method POST, path /sz, status 201", req)
	}
	if _, ok := req["duration_ms"].(float64); !ok {
		t.Errorf("request line has no numeric duration_ms: %v", req)
	}
}

func TestRequestsIncomingRequestID(t *testing.T) {
	long := strings.Repeat("a", 64)
	tests := []struct {
		name, incoming string
		kept           bool
	}{
		{"letters, digits and ._-", "abc.DEF_123-x", true},
		{"64 characters", long, true},
		{"65 characters", long + "a", false},
		{"space", "abc def", false},
		{"newline", "abc\ndef", false},
		{"non-ASCII", "zahtev-đ", false},
		{"quote", `abc"`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/sz", nil)
			req.Header.Set("X-Request-ID", tt.incoming)
			rec, logs := serve(t, req, http.StatusOK)

			got := rec.Header().Get("X-Request-ID")
			if tt.kept && got != tt.incoming {
				t.Errorf("X-Request-ID = %q, want the incoming %q", got, tt.incoming)
			}
			if !tt.kept {
				if got == tt.incoming {
					t.Errorf("invalid incoming X-Request-ID %q was kept", tt.incoming)
				}
				if _, err := uuid.Parse(got); err != nil || uuid.MustParse(got).Version() != 7 {
					t.Errorf("X-Request-ID = %q, want a new UUIDv7", got)
				}
			}
			if logs[len(logs)-1]["request_id"] != got {
				t.Errorf("request line has request_id %v, response has %q", logs[len(logs)-1]["request_id"], got)
			}
		})
	}
}

func TestRequestsLevel(t *testing.T) {
	tests := []struct {
		path   string
		status int
		want   string
	}{
		{"/sz", http.StatusOK, "INFO"},
		{"/sz", http.StatusFound, "INFO"},
		{"/sz", http.StatusBadRequest, "WARN"},
		{"/sz", http.StatusNotFound, "WARN"},
		{"/sz", http.StatusInternalServerError, "ERROR"},
		{"/sz", http.StatusServiceUnavailable, "ERROR"},
		{"/health", http.StatusOK, "DEBUG"},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s %d", tt.path, tt.status), func(t *testing.T) {
			_, logs := serve(t, httptest.NewRequest(http.MethodGet, tt.path, nil), tt.status)
			if got := logs[len(logs)-1]["level"]; got != tt.want {
				t.Errorf("level = %v, want %s", got, tt.want)
			}
		})
	}
}

func TestRequestsHealthHiddenAtInfo(t *testing.T) {
	var buf bytes.Buffer
	ok := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	logging.Requests(slog.New(logging.NewHandler(&buf, slog.LevelInfo)), ok).
		ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/health", nil))
	if buf.Len() != 0 {
		t.Errorf("GET /health logged at info level: %s", buf.String())
	}
}

func TestRequestsPathWithoutQuery(t *testing.T) {
	_, logs := serve(t, httptest.NewRequest(http.MethodGet, "/sz?email=ana@example.com&token=abc", nil), http.StatusOK)
	req := logs[len(logs)-1]
	if req["path"] != "/sz" {
		t.Errorf("path = %v, want /sz", req["path"])
	}
	for k, v := range req {
		if s, ok := v.(string); ok && (strings.Contains(s, "ana@") || strings.Contains(s, "token")) {
			t.Errorf("field %s leaks the query string: %q", k, s)
		}
	}
}
