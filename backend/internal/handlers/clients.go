package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"kaikio/internal/httpx"
	"kaikio/internal/models"
)

// --- Manual bookings ---

type manualBookingRequest struct {
	ServiceID   int64  `json:"service_id"`
	StartsAt    string `json:"starts_at"` // RFC3339 or "2006-01-02T15:04" in the master's timezone
	ClientName  string `json:"client_name"`
	ClientPhone string `json:"client_phone"`
	ClientNote  string `json:"client_note"`
}

// CreateBooking adds a booking the master took by phone or in person.
// Unlike the public page it may go outside working hours or notice limits,
// but it still can't overlap another confirmed booking.
func (h *MasterHandler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	var req manualBookingRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	req.ClientName = strings.TrimSpace(req.ClientName)
	req.ClientNote = strings.TrimSpace(req.ClientNote)
	phone, ok := normalizePhone(req.ClientPhone)
	startsAt, err := parseLocalTime(req.StartsAt, masterLoc(m))
	switch {
	case req.ServiceID == 0:
		httpx.Error(w, r, http.StatusBadRequest, "service_required")
		return
	case err != nil:
		httpx.Error(w, r, http.StatusBadRequest, "booking_time_invalid")
		return
	case req.ClientName == "" || len([]rune(req.ClientName)) > 100:
		httpx.Error(w, r, http.StatusBadRequest, "client_name_required")
		return
	case !ok:
		httpx.Error(w, r, http.StatusBadRequest, "phone_invalid")
		return
	case len([]rune(req.ClientNote)) > 1000:
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}

	ctx := r.Context()
	s, err := scanService(h.DB.QueryRow(ctx, `SELECT `+serviceCols+` FROM services
		WHERE id = $1 AND master_id = $2`, req.ServiceID, m.ID))
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusNotFound, "service_not_found")
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}

	endsAt := startsAt.Add(time.Duration(s.DurationMin) * time.Minute)
	b, err := scanBooking(h.DB.QueryRow(ctx, `
		INSERT INTO bookings (master_id, service_id, service_name, price, duration_min,
			client_name, client_phone, client_note, client_locale, starts_at, ends_at, cancel_token, source)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, 'manual') RETURNING `+bookingCols,
		m.ID, s.ID, s.Name, s.Price, s.DurationMin, req.ClientName, phone, req.ClientNote,
		m.Locale, startsAt, endsAt, newToken()))
	if pgCode(err) == pgExclusionViolation {
		httpx.Error(w, r, http.StatusConflict, "slot_unavailable")
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusCreated, b)
}

// --- Client base ---

// Client is one phone number from the master's bookings. A booking counts as
// a visit when it was marked completed, or when it is in the past and still
// confirmed (the master didn't mark it either way).
type Client struct {
	Phone     string     `json:"phone"`
	Name      string     `json:"name"` // from the latest booking
	Bookings  int        `json:"bookings"`
	Visits    int        `json:"visits"`
	NoShows   int        `json:"no_shows"`
	Spent     int        `json:"spent"`
	FirstAt   time.Time  `json:"first_at"`
	LastVisit *time.Time `json:"last_visit"`
	NextAt    *time.Time `json:"next_at"`
	Note      string     `json:"note"`
}

const clientsQuery = `
	SELECT a.client_phone, n.client_name, a.bookings, a.visits, a.no_shows, a.spent,
	       a.first_at, a.last_visit, a.next_at, COALESCE(cn.note, '')
	  FROM (
		SELECT client_phone,
		       count(*) AS bookings,
		       count(*) FILTER (WHERE ` + visitCond + `) AS visits,
		       count(*) FILTER (WHERE status = 'no_show') AS no_shows,
		       COALESCE(sum(price) FILTER (WHERE ` + visitCond + `), 0) AS spent,
		       min(starts_at) AS first_at,
		       max(starts_at) FILTER (WHERE ` + visitCond + `) AS last_visit,
		       min(starts_at) FILTER (WHERE status = 'confirmed' AND starts_at >= now()) AS next_at,
		       max(starts_at) AS latest
		  FROM bookings
		 WHERE master_id = $1 AND ($2 = '' OR client_phone = $2)
		 GROUP BY client_phone
	  ) a
	  JOIN (
		SELECT DISTINCT ON (client_phone) client_phone, client_name
		  FROM bookings
		 WHERE master_id = $1 AND ($2 = '' OR client_phone = $2)
		 ORDER BY client_phone, created_at DESC
	  ) n USING (client_phone)
	  LEFT JOIN client_notes cn ON cn.master_id = $1 AND cn.client_phone = a.client_phone
	 ORDER BY a.latest DESC`

const visitCond = `(status = 'completed' OR (status = 'confirmed' AND ends_at < now()))`

func (h *MasterHandler) loadClients(ctx context.Context, masterID int64, phone string) ([]Client, error) {
	rows, err := h.DB.Query(ctx, clientsQuery, masterID, phone)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Client{}
	for rows.Next() {
		var c Client
		if err := rows.Scan(&c.Phone, &c.Name, &c.Bookings, &c.Visits, &c.NoShows, &c.Spent,
			&c.FirstAt, &c.LastVisit, &c.NextAt, &c.Note); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (h *MasterHandler) ListClients(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	clients, err := h.loadClients(r.Context(), m.ID, "")
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusOK, clients)
}

// GetClient returns one client with all their bookings, newest first.
func (h *MasterHandler) GetClient(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	// Not `ok`: a number stored before validation got stricter must still open.
	phone, _ := normalizePhone(r.PathValue("phone"))
	if phone == "" {
		httpx.Error(w, r, http.StatusNotFound, "client_not_found")
		return
	}
	ctx := r.Context()
	clients, err := h.loadClients(ctx, m.ID, phone)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	if len(clients) == 0 {
		httpx.Error(w, r, http.StatusNotFound, "client_not_found")
		return
	}
	rows, err := h.DB.Query(ctx, `SELECT `+bookingCols+` FROM bookings
		WHERE master_id = $1 AND client_phone = $2 ORDER BY starts_at DESC`, m.ID, phone)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	defer rows.Close()
	history := []models.Booking{}
	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			httpx.Error(w, r, http.StatusInternalServerError, "internal")
			return
		}
		history = append(history, *b)
	}
	if err := rows.Err(); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"client": clients[0], "bookings": history})
}

// PutClientNote saves the master's private note about a client.
func (h *MasterHandler) PutClientNote(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	var req struct {
		Note string `json:"note"`
	}
	if err := httpx.Decode(r, &req); err != nil || len([]rune(req.Note)) > 2000 {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	// Not `ok`: a number stored before validation got stricter must still open.
	phone, _ := normalizePhone(r.PathValue("phone"))
	if phone == "" {
		httpx.Error(w, r, http.StatusNotFound, "client_not_found")
		return
	}
	ctx := r.Context()
	var exists bool
	if err := h.DB.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM bookings WHERE master_id = $1 AND client_phone = $2)`,
		m.ID, phone).Scan(&exists); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	if !exists {
		httpx.Error(w, r, http.StatusNotFound, "client_not_found")
		return
	}
	note := strings.TrimSpace(req.Note)
	if _, err := h.DB.Exec(ctx, `INSERT INTO client_notes (master_id, client_phone, note) VALUES ($1, $2, $3)
		ON CONFLICT (master_id, client_phone) DO UPDATE SET note = EXCLUDED.note, updated_at = now()`,
		m.ID, phone, note); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"note": note})
}
