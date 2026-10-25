package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"kaikio/internal/httpx"
)

// Log gives every request an id (Cloudflare's CF-Ray when there is one),
// returns it in X-Request-ID, logs one line per request and turns a panic
// into a logged 500 instead of a dropped connection.
func Log(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("CF-Ray")
		if id == "" {
			b := make([]byte, 8)
			_, _ = rand.Read(b) // never fails (crypto/rand docs)
			id = hex.EncodeToString(b)
		}
		r = r.WithContext(httpx.WithRequestID(r.Context(), id))
		w.Header().Set("X-Request-ID", id)
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		start := time.Now()

		defer func() {
			if p := recover(); p != nil {
				if err, ok := p.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(p) // net/http's way to abort a response; it handles it itself
				}
				slog.ErrorContext(r.Context(), "panic", "err", fmt.Sprint(p), "route", r.Pattern,
					"request_id", id, "stack", string(debug.Stack()))
				if !sw.wrote {
					httpx.Error(sw, r, http.StatusInternalServerError, "internal")
				}
			}
			if r.Pattern == "GET /health" {
				return
			}
			// The route pattern, not the path: paths carry booking tokens.
			slog.InfoContext(r.Context(), "request", "method", r.Method, "route", r.Pattern, "status", sw.status,
				"ms", time.Since(start).Milliseconds(), "request_id", id)
		}()
		next.ServeHTTP(sw, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (w *statusWriter) WriteHeader(code int) {
	if !w.wrote {
		w.status, w.wrote = code, true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	w.wrote = true
	return w.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the underlying writer.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
