package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"kaikio/internal/auth"
	"kaikio/internal/httpx"
	"kaikio/internal/ratelimit"
	"kaikio/internal/telegram"
)

// Client accounts (#9): a client signs in by sharing their phone number with
// the Telegram bot. Telegram verifies the number, so a session's phone is
// trusted and shows every booking made with it, at any master. See ADR 0010.

const (
	clientLoginTTL   = 10 * time.Minute
	clientSessionTTL = 90 * 24 * time.Hour
	// The browser sends the session in this header; it never goes in a cookie,
	// so other sites can't make requests with it.
	clientTokenHeader = "X-Client-Token"
)

var clientLoginIP = ratelimit.New(20, time.Minute)

// StartClientLogin opens a sign-in: the browser gets a t.me link for the
// person to tap and a secret it keeps to collect the session afterwards.
func (h *PublicHandler) StartClientLogin(w http.ResponseWriter, r *http.Request) {
	if limited(w, r, clientLoginIP, ratelimit.ClientIP(r)) {
		return
	}
	if h.botName() == "" {
		httpx.Error(w, r, http.StatusServiceUnavailable, "telegram_unavailable")
		return
	}
	// Old attempts and sessions go here, so neither table grows forever.
	if _, err := h.DB.Exec(r.Context(), `WITH a AS (DELETE FROM client_logins WHERE created_at < now() - interval '1 day')
		DELETE FROM client_sessions WHERE expires_at < now()`); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	code := newToken()
	secret, hash := auth.NewResetToken()
	if _, err := h.DB.Exec(r.Context(), `INSERT INTO client_logins (code, secret_hash) VALUES ($1, $2)`, code, hash); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]string{
		"code":   code,
		"secret": secret,
		"url":    "https://t.me/" + h.botName() + "?start=l_" + code,
	})
}

// CheckClientLogin answers 202 until the person has shared their number in
// the bot, then once with the session token.
func (h *PublicHandler) CheckClientLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code   string `json:"code"`
		Secret string `json:"secret"`
	}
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
	var phone *string
	var chat *int64
	err = tx.QueryRow(ctx, `SELECT phone, chat_id FROM client_logins
		WHERE code = $1 AND secret_hash = $2 AND created_at > $3 FOR UPDATE`,
		req.Code, auth.HashResetToken(req.Secret), time.Now().Add(-clientLoginTTL)).Scan(&phone, &chat)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusGone, "login_expired")
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	if phone == nil || chat == nil {
		httpx.JSON(w, http.StatusAccepted, map[string]string{"status": "pending"})
		return
	}
	token, hash := auth.NewResetToken()
	_, err1 := tx.Exec(ctx, `DELETE FROM client_logins WHERE code = $1`, req.Code)
	_, err2 := tx.Exec(ctx, `INSERT INTO client_sessions (token_hash, phone, chat_id, expires_at) VALUES ($1, $2, $3, $4)`,
		hash, *phone, *chat, time.Now().Add(clientSessionTTL))
	if err := errors.Join(err1, err2, tx.Commit(ctx)); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"token": token, "phone": *phone})
}

type clientSession struct {
	phone string
	chat  int64
}

// session is the signed-in client, or nil without a valid token.
func (h *PublicHandler) session(ctx context.Context, r *http.Request) (*clientSession, error) {
	token := strings.TrimSpace(r.Header.Get(clientTokenHeader))
	if token == "" {
		return nil, nil
	}
	var s clientSession
	err := h.DB.QueryRow(ctx, `SELECT phone, chat_id FROM client_sessions WHERE token_hash = $1 AND expires_at > now()`,
		auth.HashResetToken(token)).Scan(&s.phone, &s.chat)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// requireSession answers 401 when the client isn't signed in.
func (h *PublicHandler) requireSession(w http.ResponseWriter, r *http.Request) *clientSession {
	s, err := h.session(r.Context(), r)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return nil
	}
	if s == nil {
		httpx.Error(w, r, http.StatusUnauthorized, "unauthorized")
		return nil
	}
	return s
}

// ClientMe is the signed-in client's phone and the name from their latest booking.
func (h *PublicHandler) ClientMe(w http.ResponseWriter, r *http.Request) {
	s := h.requireSession(w, r)
	if s == nil {
		return
	}
	var name string
	err := h.DB.QueryRow(r.Context(), `SELECT client_name FROM bookings WHERE client_phone = $1
		ORDER BY created_at DESC LIMIT 1`, s.phone).Scan(&name)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"phone": s.phone, "name": name})
}

// ClientBooking is one row of "My bookings"; cancel_token opens its page.
type ClientBooking struct {
	ServiceID   *int64    `json:"service_id"`
	ServiceName string    `json:"service_name"`
	Price       int       `json:"price"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	Status      string    `json:"status"`
	CancelToken string    `json:"cancel_token"`
	MasterName  string    `json:"master_name"`
	MasterSlug  string    `json:"master_slug"`
	Address     string    `json:"address"`
	Timezone    string    `json:"timezone"`
}

const clientBookingsLimit = 100

// ClientBookings lists the bookings made with the client's phone at every
// master, newest first.
func (h *PublicHandler) ClientBookings(w http.ResponseWriter, r *http.Request) {
	s := h.requireSession(w, r)
	if s == nil {
		return
	}
	rows, err := h.DB.Query(r.Context(), `SELECT b.service_id, b.service_name, b.price, b.starts_at, b.ends_at,
		b.status, b.cancel_token, m.display_name, m.slug, m.address, m.timezone
		FROM bookings b JOIN masters m ON m.id = b.master_id
		WHERE b.client_phone = $1 ORDER BY b.starts_at DESC LIMIT $2`, s.phone, clientBookingsLimit)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	defer rows.Close()
	list := []ClientBooking{}
	for rows.Next() {
		var b ClientBooking
		if err := rows.Scan(&b.ServiceID, &b.ServiceName, &b.Price, &b.StartsAt, &b.EndsAt, &b.Status,
			&b.CancelToken, &b.MasterName, &b.MasterSlug, &b.Address, &b.Timezone); err != nil {
			httpx.Error(w, r, http.StatusInternalServerError, "internal")
			return
		}
		list = append(list, b)
	}
	if rows.Err() != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}

func (h *PublicHandler) ClientLogout(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimSpace(r.Header.Get(clientTokenHeader))
	if _, err := h.DB.Exec(r.Context(), `DELETE FROM client_sessions WHERE token_hash = $1`, auth.HashResetToken(token)); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// sessionChat is the signed-in client's Telegram chat when they book with
// their own verified phone, so reminders for the new booking come by
// themselves. Any error just means no reminders.
func (h *PublicHandler) sessionChat(ctx context.Context, r *http.Request, phone string) *int64 {
	s, err := h.session(ctx, r)
	if err != nil || s == nil || s.phone != phone {
		return nil
	}
	return &s.chat
}

// --- The bot's side of signing in ---

// startClientLogin ties a sign-in code to the chat and asks for the number.
func (n *Notifier) startClientLogin(ctx context.Context, chat int64, code, lang string) {
	tag, err := n.DB.Exec(ctx, `UPDATE client_logins SET chat_id = $2
		WHERE code = $1 AND confirmed_at IS NULL AND created_at > $3`, code, chat, time.Now().Add(-clientLoginTTL))
	if err != nil {
		log.Printf("telegram login start: %v", err)
		return
	}
	if tag.RowsAffected() == 0 {
		n.reply(ctx, chat, botText(lang, "login_expired"), telegram.NoKeyboard)
		return
	}
	n.reply(ctx, chat, botText(lang, "login_share"), telegram.ShareContact(botText(lang, "login_button")))
}

// confirmClientLogin takes the shared number for the chat's open sign-in.
// Only the sender's own contact counts: anyone can forward someone else's.
func (n *Notifier) confirmClientLogin(ctx context.Context, msg *telegram.Message, lang string) {
	chat := msg.Chat.ID
	c := msg.Contact
	if msg.From == nil || c.UserID != msg.From.ID {
		n.reply(ctx, chat, botText(lang, "login_not_own"), nil)
		return
	}
	phone, ok := normalizePhone(c.PhoneNumber)
	if !ok {
		n.reply(ctx, chat, botText(lang, "login_expired"), telegram.NoKeyboard)
		return
	}
	tag, err := n.DB.Exec(ctx, `UPDATE client_logins SET phone = $2, confirmed_at = now()
		WHERE chat_id = $1 AND confirmed_at IS NULL AND created_at > $3`, chat, phone, time.Now().Add(-clientLoginTTL))
	if err != nil {
		log.Printf("telegram login confirm: %v", err)
		return
	}
	if tag.RowsAffected() == 0 {
		n.reply(ctx, chat, botText(lang, "login_expired"), telegram.NoKeyboard)
		return
	}
	n.reply(ctx, chat, botText(lang, "login_done"), telegram.NoKeyboard)
}

func (n *Notifier) reply(ctx context.Context, chat int64, text string, markup any) {
	if err := n.Bot.SendMarkup(ctx, chat, text, markup); err != nil {
		log.Printf("telegram reply: %v", err)
	}
}
