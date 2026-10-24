package handlers

import (
	"context"
	"errors"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kaikio/internal/auth"
	"kaikio/internal/httpx"
	"kaikio/internal/i18n"
	"kaikio/internal/mail"
	"kaikio/internal/middleware"
	"kaikio/internal/models"
	"kaikio/internal/ratelimit"
)

const (
	resetLinkTTL = time.Hour
	emailLinkTTL = 24 * time.Hour
)

type AuthHandler struct {
	DB        *pgxpool.Pool
	JWTSecret string
	Mail      mail.Sender
	// AppURL is where reset links point, e.g. https://app.kaikio.com.
	// It comes from config, never from the request's Host header.
	AppURL string

	loginIP, loginEmail *ratelimit.Limiter
	registerIP          *ratelimit.Limiter
	forgotIP, forgotTo  *ratelimit.Limiter
	resetIP             *ratelimit.Limiter
	accountUser         *ratelimit.Limiter
}

func NewAuthHandler(db *pgxpool.Pool, jwtSecret string, sender mail.Sender, appURL string) *AuthHandler {
	return &AuthHandler{
		DB:        db,
		JWTSecret: jwtSecret,
		Mail:      sender,
		AppURL:    strings.TrimRight(appURL, "/"),

		loginIP:     ratelimit.New(10, time.Minute),
		loginEmail:  ratelimit.New(10, 15*time.Minute),
		registerIP:  ratelimit.New(10, time.Minute),
		forgotIP:    ratelimit.New(5, time.Minute),
		forgotTo:    ratelimit.New(3, time.Hour),
		resetIP:     ratelimit.New(10, time.Minute),
		accountUser: ratelimit.New(10, 15*time.Minute),
	}
}

// limited answers 429 with Retry-After when key is over l's limit.
func limited(w http.ResponseWriter, r *http.Request, l *ratelimit.Limiter, key string) bool {
	ok, wait := l.Allow(key)
	if ok {
		return false
	}
	w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
	httpx.Error(w, r, http.StatusTooManyRequests, "too_many_attempts")
	return true
}

func normalizeEmail(email string) string {
	return strings.TrimSpace(strings.ToLower(email))
}

func validEmail(email string) bool {
	local, domain, ok := strings.Cut(email, "@")
	return ok && local != "" && strings.Contains(domain, ".") && len(email) <= 254 &&
		!strings.ContainsAny(email, " \t\r\n<>,;")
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

func (h *AuthHandler) respondWithToken(w http.ResponseWriter, r *http.Request, status int, user models.User) {
	token, err := auth.GenerateToken(h.JWTSecret, user.ID, user.Email, user.TokenVersion)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, status, authResponse{Token: token, User: user})
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if limited(w, r, h.registerIP, ratelimit.ClientIP(r)) {
		return
	}
	var req registerRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}

	req.Email = normalizeEmail(req.Email)
	if !validEmail(req.Email) {
		httpx.Error(w, r, http.StatusBadRequest, "email_invalid")
		return
	}
	if code := auth.ValidatePassword(req.Password, req.Email); code != "" {
		httpx.Error(w, r, http.StatusBadRequest, code)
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
		 RETURNING id, email, locale, token_version, created_at`,
		req.Email, hash, req.Locale,
	).Scan(&user.ID, &user.Email, &user.Locale, &user.TokenVersion, &user.CreatedAt)

	if err != nil {
		if pgCode(err) == pgUniqueViolation {
			httpx.Error(w, r, http.StatusConflict, "email_taken")
			return
		}
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}

	h.respondWithToken(w, r, http.StatusCreated, user)
}

// over answers 429 when key already has too many failed attempts in l,
// without counting this one (see Limiter.Fail).
func over(w http.ResponseWriter, r *http.Request, l *ratelimit.Limiter, key string) bool {
	ok, wait := l.Check(key)
	if ok {
		return false
	}
	w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
	httpx.Error(w, r, http.StatusTooManyRequests, "too_many_attempts")
	return true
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

	req.Email = normalizeEmail(req.Email)
	if limited(w, r, h.loginIP, ratelimit.ClientIP(r)) || over(w, r, h.loginEmail, req.Email) {
		return
	}

	var user models.User
	err := h.DB.QueryRow(r.Context(),
		`SELECT id, email, password_hash, locale, token_version, created_at FROM users WHERE email = $1`,
		req.Email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Locale, &user.TokenVersion, &user.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			h.loginEmail.Fail(req.Email)
			httpx.Error(w, r, http.StatusUnauthorized, "invalid_credentials")
			return
		}
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}

	if !auth.CheckPassword(user.PasswordHash, req.Password) {
		h.loginEmail.Fail(req.Email)
		httpx.Error(w, r, http.StatusUnauthorized, "invalid_credentials")
		return
	}

	h.respondWithToken(w, r, http.StatusOK, user)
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

// currentUser loads the signed-in user and checks their current password,
// which every account change asks for again.
func (h *AuthHandler) currentUser(w http.ResponseWriter, r *http.Request, password string) (models.User, bool) {
	var user models.User
	userID := middleware.UserID(r)
	if limited(w, r, h.accountUser, strconv.FormatInt(userID, 10)) {
		return user, false
	}
	err := h.DB.QueryRow(r.Context(),
		`SELECT id, email, password_hash, locale, token_version, created_at FROM users WHERE id = $1`, userID,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Locale, &user.TokenVersion, &user.CreatedAt)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return user, false
	}
	if !auth.CheckPassword(user.PasswordHash, password) {
		httpx.Error(w, r, http.StatusBadRequest, "current_password_wrong")
		return user, false
	}
	return user, true
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// ChangePassword sets a new password and signs out every other device. The
// response carries a fresh token for this one.
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var req changePasswordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	user, ok := h.currentUser(w, r, req.CurrentPassword)
	if !ok {
		return
	}
	if code := auth.ValidatePassword(req.NewPassword, user.Email); code != "" {
		httpx.Error(w, r, http.StatusBadRequest, code)
		return
	}
	if err := h.setPassword(r.Context(), &user, req.NewPassword, ""); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	h.respondWithToken(w, r, http.StatusOK, user)
}

// setPassword stores a new hash, bumps the token version and burns any
// reset and email-change links still out there.
// errLinkUsed: the reset link was used or expired while the request ran.
var errLinkUsed = errors.New("reset link already used")

// setPassword saves a new password and signs out every device. resetHash,
// when set, is the reset link being used.
func (h *AuthHandler) setPassword(ctx context.Context, user *models.User, password string, resetHash string) error {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// A reset link is claimed here, so two requests with one link can't both
	// set a password.
	if resetHash != "" {
		tag, err := tx.Exec(ctx, `UPDATE password_resets SET used_at = now()
			WHERE token_hash = $1 AND user_id = $2 AND used_at IS NULL AND expires_at > now()`, resetHash, user.ID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errLinkUsed
		}
	}
	if err := tx.QueryRow(ctx,
		`UPDATE users SET password_hash = $2, token_version = token_version + 1
		 WHERE id = $1 RETURNING token_version`, user.ID, hash,
	).Scan(&user.TokenVersion); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE password_resets SET used_at = now() WHERE user_id = $1 AND used_at IS NULL`, user.ID,
	); err != nil {
		return err
	}
	// An email change someone started with the old password stops here too.
	if _, err := tx.Exec(ctx,
		`UPDATE email_changes SET used_at = now() WHERE user_id = $1 AND used_at IS NULL`, user.ID,
	); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type changeEmailRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// ChangeEmail starts an email change: it emails a confirmation link to the
// new address and changes nothing yet, so a typo can't lock the master out.
func (h *AuthHandler) ChangeEmail(w http.ResponseWriter, r *http.Request) {
	var req changeEmailRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	req.Email = normalizeEmail(req.Email)
	if !validEmail(req.Email) {
		httpx.Error(w, r, http.StatusBadRequest, "email_invalid")
		return
	}
	user, ok := h.currentUser(w, r, req.Password)
	if !ok {
		return
	}
	if req.Email == user.Email {
		httpx.Error(w, r, http.StatusBadRequest, "email_same")
		return
	}
	var taken bool
	if err := h.DB.QueryRow(r.Context(),
		`SELECT EXISTS (SELECT 1 FROM users WHERE email = $1)`, req.Email,
	).Scan(&taken); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	if taken {
		httpx.Error(w, r, http.StatusConflict, "email_taken")
		return
	}

	// Only the newest link works: an older one may point to a mistyped address.
	if _, err := h.DB.Exec(r.Context(),
		`UPDATE email_changes SET used_at = now() WHERE user_id = $1 AND used_at IS NULL`, user.ID,
	); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	token, hash := auth.NewResetToken()
	if _, err := h.DB.Exec(r.Context(),
		`INSERT INTO email_changes (user_id, new_email, token_hash, expires_at) VALUES ($1, $2, $3, $4)`,
		user.ID, req.Email, hash, time.Now().Add(emailLinkTTL),
	); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	h.sendLater(mail.ConfirmEmail(i18n.FromRequest(r), req.Email, h.AppURL+"/confirm-email?token="+token))
	httpx.JSON(w, http.StatusAccepted, map[string]string{"pending_email": req.Email})
}

type confirmEmailRequest struct {
	Token string `json:"token"`
}

// ConfirmEmail finishes an email change from the link sent to the new
// address. It signs out every device, tells the old address, and signs in
// whoever opened the link: only the owner of the new address can.
func (h *AuthHandler) ConfirmEmail(w http.ResponseWriter, r *http.Request) {
	if limited(w, r, h.resetIP, ratelimit.ClientIP(r)) {
		return
	}
	var req confirmEmailRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}

	ctx := r.Context()
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	defer tx.Rollback(ctx)

	var user models.User
	var oldEmail string
	err = tx.QueryRow(ctx,
		`UPDATE email_changes SET used_at = now()
		 WHERE token_hash = $1 AND used_at IS NULL AND expires_at > now()
		 RETURNING user_id, new_email`,
		auth.HashResetToken(strings.TrimSpace(req.Token)),
	).Scan(&user.ID, &user.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusBadRequest, "email_link_invalid")
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	err = tx.QueryRow(ctx,
		`UPDATE users u SET email = $2, token_version = u.token_version + 1
		 FROM users old WHERE u.id = $1 AND old.id = u.id
		 RETURNING old.email, u.locale, u.token_version, u.created_at`, user.ID, user.Email,
	).Scan(&oldEmail, &user.Locale, &user.TokenVersion, &user.CreatedAt)
	if err != nil {
		if pgCode(err) == pgUniqueViolation {
			httpx.Error(w, r, http.StatusConflict, "email_taken")
			return
		}
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	// Links sent before the change, to either address, die with it.
	if _, err := tx.Exec(ctx,
		`UPDATE password_resets SET used_at = now() WHERE user_id = $1 AND used_at IS NULL`, user.ID,
	); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	if _, err := tx.Exec(ctx,
		`UPDATE email_changes SET used_at = now() WHERE user_id = $1 AND used_at IS NULL`, user.ID,
	); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	if err := tx.Commit(ctx); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}

	h.sendLater(mail.EmailChanged(user.Locale, oldEmail, user.Email))
	h.respondWithToken(w, r, http.StatusOK, user)
}

type forgotPasswordRequest struct {
	Email string `json:"email"`
}

// ForgotPassword emails a one-time reset link. It answers 204 whether or not
// the email has an account, so it can't be used to find out who signed up.
func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req forgotPasswordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	req.Email = normalizeEmail(req.Email)
	if !validEmail(req.Email) {
		httpx.Error(w, r, http.StatusBadRequest, "email_invalid")
		return
	}
	if limited(w, r, h.forgotIP, ratelimit.ClientIP(r)) || limited(w, r, h.forgotTo, req.Email) {
		return
	}

	var userID int64
	var locale string
	err := h.DB.QueryRow(r.Context(),
		`SELECT id, locale FROM users WHERE email = $1`, req.Email,
	).Scan(&userID, &locale)
	if errors.Is(err, pgx.ErrNoRows) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}

	token, hash := auth.NewResetToken()
	if _, err := h.DB.Exec(r.Context(),
		`INSERT INTO password_resets (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`,
		userID, hash, time.Now().Add(resetLinkTTL),
	); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}

	// The page the link opens is shown in the language the master asked in.
	lang := i18n.FromRequest(r)
	if r.Header.Get("X-Lang") == "" && r.URL.Query().Get("lang") == "" {
		lang = locale
	}
	link := h.AppURL + "/reset?token=" + token
	h.sendLater(mail.PasswordReset(lang, req.Email, link))
	w.WriteHeader(http.StatusNoContent)
}

type resetPasswordRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

// ResetPassword sets a new password from a reset link and signs the master
// in. Every other device is signed out.
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	if limited(w, r, h.resetIP, ratelimit.ClientIP(r)) {
		return
	}
	var req resetPasswordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}

	var user models.User
	err := h.DB.QueryRow(r.Context(),
		`SELECT u.id, u.email, u.locale, u.created_at
		 FROM password_resets p JOIN users u ON u.id = p.user_id
		 WHERE p.token_hash = $1 AND p.used_at IS NULL AND p.expires_at > now()`,
		auth.HashResetToken(strings.TrimSpace(req.Token)),
	).Scan(&user.ID, &user.Email, &user.Locale, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusBadRequest, "reset_link_invalid")
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}

	if code := auth.ValidatePassword(req.Password, user.Email); code != "" {
		httpx.Error(w, r, http.StatusBadRequest, code)
		return
	}
	err = h.setPassword(r.Context(), &user, req.Password, auth.HashResetToken(strings.TrimSpace(req.Token)))
	if errors.Is(err, errLinkUsed) {
		httpx.Error(w, r, http.StatusBadRequest, "reset_link_invalid")
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	h.respondWithToken(w, r, http.StatusOK, user)
}

// sendLater sends m in the background: the answer shouldn't wait for the
// mail provider, and a slow send would hint that the account exists.
func (h *AuthHandler) sendLater(m mail.Message) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := h.Mail.Send(ctx, m); err != nil {
			log.Printf("mail to %s failed: %v", m.To, err)
		}
	}()
}
