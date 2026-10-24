package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kaikio/internal/auth"
	"kaikio/internal/httpx"
)

type contextKey string

const UserIDKey contextKey = "userID"
const UserEmailKey contextKey = "userEmail"

// RequireAuth checks the bearer token and that it was issued after the
// user's last password or email change (users.token_version).
func RequireAuth(secret string, db *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				httpx.Error(w, r, http.StatusUnauthorized, "unauthorized")
				return
			}

			claims, err := auth.ParseToken(secret, parts[1])
			if err != nil {
				httpx.Error(w, r, http.StatusUnauthorized, "token_invalid")
				return
			}

			var version int
			err = db.QueryRow(r.Context(),
				`SELECT token_version FROM users WHERE id = $1`, claims.UserID,
			).Scan(&version)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				httpx.Error(w, r, http.StatusInternalServerError, "internal")
				return
			}
			if err != nil || version != claims.Version {
				httpx.Error(w, r, http.StatusUnauthorized, "token_invalid")
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, UserEmailKey, claims.Email)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserID(r *http.Request) int64 {
	id, _ := r.Context().Value(UserIDKey).(int64)
	return id
}
