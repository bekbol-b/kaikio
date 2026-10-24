package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kaikio/internal/auth"
	"kaikio/internal/httpx"
	"kaikio/internal/i18n"
	"kaikio/internal/middleware"
	"kaikio/internal/models"
)

type AuthHandler struct {
	DB        *pgxpool.Pool
	JWTSecret string
}

func NewAuthHandler(db *pgxpool.Pool, jwtSecret string) *AuthHandler {
	return &AuthHandler{DB: db, JWTSecret: jwtSecret}
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Locale   string `json:"locale"`
}

type authResponse struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Email == "" || !strings.Contains(req.Email, "@") {
		httpx.Error(w, r, http.StatusBadRequest, "email_invalid")
		return
	}
	if len(req.Password) < 8 {
		httpx.Error(w, r, http.StatusBadRequest, "password_short")
		return
	}

	if !i18n.IsSupported(req.Locale) {
		req.Locale = i18n.FromRequest(r)
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}

	var user models.User
	err = h.DB.QueryRow(r.Context(),
		`INSERT INTO users (email, password_hash, locale) VALUES ($1, $2, $3)
		 RETURNING id, email, locale, created_at`,
		req.Email, hash, req.Locale,
	).Scan(&user.ID, &user.Email, &user.Locale, &user.CreatedAt)

	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			httpx.Error(w, r, http.StatusConflict, "email_taken")
			return
		}
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}

	token, err := auth.GenerateToken(h.JWTSecret, user.ID, user.Email)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}

	httpx.JSON(w, http.StatusCreated, authResponse{Token: token, User: user})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	var user models.User
	err := h.DB.QueryRow(r.Context(),
		`SELECT id, email, password_hash, locale, created_at FROM users WHERE email = $1`,
		req.Email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Locale, &user.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.Error(w, r, http.StatusUnauthorized, "invalid_credentials")
			return
		}
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}

	if !auth.CheckPassword(user.PasswordHash, req.Password) {
		httpx.Error(w, r, http.StatusUnauthorized, "invalid_credentials")
		return
	}

	token, err := auth.GenerateToken(h.JWTSecret, user.ID, user.Email)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}

	httpx.JSON(w, http.StatusOK, authResponse{Token: token, User: user})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r)

	var user models.User
	err := h.DB.QueryRow(r.Context(),
		`SELECT id, email, locale, created_at FROM users WHERE id = $1`,
		userID,
	).Scan(&user.ID, &user.Email, &user.Locale, &user.CreatedAt)

	if err != nil {
		httpx.Error(w, r, http.StatusNotFound, "not_found")
		return
	}

	httpx.JSON(w, http.StatusOK, user)
}
