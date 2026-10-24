package handlers

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kaikio/internal/httpx"
	"kaikio/internal/ratelimit"
)

// Chat about a booking (#11): the client writes from the booking page with
// its token, the master answers from the cabinet. Each new message goes to
// the other side in Telegram when they have connected the bot.

const maxChatMessage = 1000

// One sender can't flood the other side's Telegram.
var chatSender = ratelimit.New(10, time.Minute)

type Message struct {
	ID        int64      `json:"id"`
	Author    string     `json:"author"` // client or master
	Body      string     `json:"body"`
	CreatedAt time.Time  `json:"created_at"`
	ReadAt    *time.Time `json:"read_at"`
}

// messages lists the chat of a booking and marks what the reader got from the
// other side as read.
func messages(ctx context.Context, db *pgxpool.Pool, bookingID int64, reader string) ([]Message, error) {
	if _, err := db.Exec(ctx, `UPDATE booking_messages SET read_at = now()
		WHERE booking_id = $1 AND author <> $2 AND read_at IS NULL`, bookingID, reader); err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `SELECT id, author, body, created_at, read_at FROM booking_messages
		WHERE booking_id = $1 ORDER BY id`, bookingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Message{}
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.Author, &m.Body, &m.CreatedAt, &m.ReadAt); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

// addMessage checks and saves a message from author.
func addMessage(w http.ResponseWriter, r *http.Request, db *pgxpool.Pool, bookingID int64, author string) (*Message, bool) {
	var req struct {
		Body string `json:"body"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return nil, false
	}
	req.Body = strings.TrimSpace(req.Body)
	if req.Body == "" || len([]rune(req.Body)) > maxChatMessage {
		httpx.Error(w, r, http.StatusBadRequest, "message_invalid")
		return nil, false
	}
	if limited(w, r, chatSender, author+":"+strconv.FormatInt(bookingID, 10)) {
		return nil, false
	}
	m := Message{Author: author, Body: req.Body}
	err := db.QueryRow(r.Context(), `INSERT INTO booking_messages (booking_id, author, body) VALUES ($1, $2, $3)
		RETURNING id, created_at`, bookingID, author, req.Body).Scan(&m.ID, &m.CreatedAt)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return nil, false
	}
	return &m, true
}

// bookingIDByToken is the booking a client's link points to.
func (h *PublicHandler) bookingIDByToken(w http.ResponseWriter, r *http.Request) (int64, bool) {
	var id int64
	err := h.DB.QueryRow(r.Context(), `SELECT id FROM bookings WHERE cancel_token = $1`, r.PathValue("token")).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusNotFound, "booking_not_found")
		return 0, false
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return 0, false
	}
	return id, true
}

func (h *PublicHandler) ListMessages(w http.ResponseWriter, r *http.Request) {
	id, ok := h.bookingIDByToken(w, r)
	if !ok {
		return
	}
	list, err := messages(r.Context(), h.DB, id, "client")
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}

func (h *PublicHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	id, ok := h.bookingIDByToken(w, r)
	if !ok {
		return
	}
	m, ok := addMessage(w, r, h.DB, id, "client")
	if !ok {
		return
	}
	h.Notify.NotifyMessage(id, m.Author, m.Body)
	httpx.JSON(w, http.StatusCreated, m)
}

// masterBookingID is the booking from the path when it is the master's.
func (h *MasterHandler) masterBookingID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	master := h.current(w, r)
	if master == nil {
		return 0, false
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var found bool
	err := h.DB.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM bookings WHERE id = $1 AND master_id = $2)`,
		id, master.ID).Scan(&found)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return 0, false
	}
	if !found {
		httpx.Error(w, r, http.StatusNotFound, "booking_not_found")
		return 0, false
	}
	return id, true
}

func (h *MasterHandler) ListMessages(w http.ResponseWriter, r *http.Request) {
	id, ok := h.masterBookingID(w, r)
	if !ok {
		return
	}
	list, err := messages(r.Context(), h.DB, id, "master")
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}

func (h *MasterHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	id, ok := h.masterBookingID(w, r)
	if !ok {
		return
	}
	m, ok := addMessage(w, r, h.DB, id, "master")
	if !ok {
		return
	}
	h.Notify.NotifyMessage(id, m.Author, m.Body)
	httpx.JSON(w, http.StatusCreated, m)
}

// Chat is one booking's conversation in the cabinet's list.
type Chat struct {
	BookingID   int64     `json:"booking_id"`
	ClientName  string    `json:"client_name"`
	ServiceName string    `json:"service_name"`
	StartsAt    time.Time `json:"starts_at"`
	Status      string    `json:"status"`
	LastAuthor  string    `json:"last_author"`
	LastBody    string    `json:"last_body"`
	LastAt      time.Time `json:"last_at"`
	Unread      int       `json:"unread"`
}

// ListChats is the master's conversations, the latest first.
func (h *MasterHandler) ListChats(w http.ResponseWriter, r *http.Request) {
	master := h.current(w, r)
	if master == nil {
		return
	}
	rows, err := h.DB.Query(r.Context(), `SELECT b.id, b.client_name, b.service_name, b.starts_at, b.status,
		last.author, last.body, last.created_at,
		(SELECT count(*) FROM booking_messages u WHERE u.booking_id = b.id AND u.author = 'client' AND u.read_at IS NULL)
		FROM bookings b
		JOIN LATERAL (SELECT author, body, created_at FROM booking_messages
			WHERE booking_id = b.id ORDER BY id DESC LIMIT 1) last ON true
		WHERE b.master_id = $1 ORDER BY last.created_at DESC LIMIT 100`, master.ID)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	defer rows.Close()
	list := []Chat{}
	for rows.Next() {
		var c Chat
		if err := rows.Scan(&c.BookingID, &c.ClientName, &c.ServiceName, &c.StartsAt, &c.Status,
			&c.LastAuthor, &c.LastBody, &c.LastAt, &c.Unread); err != nil {
			httpx.Error(w, r, http.StatusInternalServerError, "internal")
			return
		}
		list = append(list, c)
	}
	if rows.Err() != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}
