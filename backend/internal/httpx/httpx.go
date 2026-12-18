// Package httpx has JSON response helpers shared by handlers and middleware.
package httpx

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"kaikio/internal/i18n"
)

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// Error writes {"error": code, "message": <code in the request's language>}.
func Error(w http.ResponseWriter, r *http.Request, status int, code string) {
	JSON(w, status, map[string]string{
		"error":   code,
		"message": i18n.T(i18n.FromRequest(r), code),
	})
}

// Internal answers 500 "internal" and logs err with the route and request
// id; the client never sees the error itself. Every 500 goes through here.
func Internal(w http.ResponseWriter, r *http.Request, err error) {
	// r.Pattern, not the path: paths carry booking tokens.
	slog.ErrorContext(r.Context(), "internal error", "err", err, "route", r.Pattern, "request_id", RequestID(r.Context()))
	Error(w, r, http.StatusInternalServerError, "internal")
}

func Decode(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	return dec.Decode(v)
}

type requestIDKey struct{}

// WithRequestID returns ctx carrying the request id that log lines and the
// X-Request-ID response header share.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// RequestID is the id set by WithRequestID, or "".
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}
