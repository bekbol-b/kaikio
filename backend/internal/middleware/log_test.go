package middleware

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kaikio/internal/httpx"
)

// captureLog sends slog output to a buffer for the length of the test.
func captureLog(t *testing.T) *bytes.Buffer {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	return &buf
}

func TestLog(t *testing.T) {
	logs := captureLog(t)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /b/{token}", func(w http.ResponseWriter, r *http.Request) {
		httpx.Internal(w, r, errors.New("db is down"))
	})
	mux.HandleFunc("GET /panic", func(w http.ResponseWriter, r *http.Request) { panic("boom") })
	h := Log(mux)

	// A 500 logs the error with the route, never the token in the path.
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/b/secret-token", nil))
	id := w.Header().Get("X-Request-ID")
	if w.Code != http.StatusInternalServerError || id == "" {
		t.Fatalf("status %d, request id %q", w.Code, id)
	}
	out := logs.String()
	for _, want := range []string{`err="db is down"`, `route="GET /b/{token}"`, "request_id=" + id, "status=500"} {
		if !strings.Contains(out, want) {
			t.Errorf("log has no %s:\n%s", want, out)
		}
	}
	if strings.Contains(out, "secret-token") {
		t.Errorf("log has the token:\n%s", out)
	}

	// Cloudflare's ray id becomes the request id.
	r := httptest.NewRequest("GET", "/b/x", nil)
	r.Header.Set("CF-Ray", "8f1e2d3c4b5a6978-FRA")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if got := w.Header().Get("X-Request-ID"); got != "8f1e2d3c4b5a6978-FRA" {
		t.Errorf("request id %q", got)
	}

	// A panic is a logged 500 with the usual error body.
	logs.Reset()
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/panic", nil))
	if w.Code != http.StatusInternalServerError || !strings.Contains(w.Body.String(), `"error":"internal"`) {
		t.Fatalf("panic: %d %s", w.Code, w.Body)
	}
	if !strings.Contains(logs.String(), "msg=panic") || !strings.Contains(logs.String(), "err=boom") {
		t.Errorf("panic not logged:\n%s", logs)
	}
}
