// Package httpx has JSON response helpers shared by handlers and middleware.
package httpx

import (
	"encoding/json"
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

func Decode(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	return dec.Decode(v)
}
