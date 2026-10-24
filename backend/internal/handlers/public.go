package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kaikio/internal/httpx"
	"kaikio/internal/i18n"
	"kaikio/internal/models"
	"kaikio/internal/schedule"
)

// PublicHandler serves the client-facing booking page; no auth.
type PublicHandler struct {
	DB *pgxpool.Pool
}

func NewPublicHandler(db *pgxpool.Pool) *PublicHandler {
	return &PublicHandler{DB: db}
}

type publicMaster struct {
	Slug        string           `json:"slug"`
	DisplayName string           `json:"display_name"`
	Bio         string           `json:"bio"`
	Phone       string           `json:"phone"`
	Address     string           `json:"address"`
	Instagram   string           `json:"instagram"`
	Timezone    string           `json:"timezone"`
	Locale      string           `json:"locale"`
	Services    []models.Service `json:"services"`
}

func (h *PublicHandler) master(w http.ResponseWriter, r *http.Request) *models.Master {
	m, err := masterBySlug(r.Context(), h.DB, r.PathValue("slug"))
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusNotFound, "master_not_found")
		return nil
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return nil
	}
	return m
}

func (h *PublicHandler) service(w http.ResponseWriter, r *http.Request, m *models.Master, id int64) *models.Service {
	s, err := scanService(h.DB.QueryRow(r.Context(), `SELECT `+serviceCols+` FROM services
		WHERE id = $1 AND master_id = $2 AND is_active`, id, m.ID))
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusNotFound, "service_not_found")
		return nil
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return nil
	}
	return s
}

func (h *PublicHandler) GetMaster(w http.ResponseWriter, r *http.Request) {
	m := h.master(w, r)
	if m == nil {
		return
	}
	services, err := listServices(r.Context(), h.DB, m.ID, true)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusOK, publicMaster{
		Slug: m.Slug, DisplayName: m.DisplayName, Bio: m.Bio, Phone: m.Phone, Address: m.Address,
		Instagram: m.Instagram, Timezone: m.Timezone, Locale: m.Locale, Services: services,
	})
}

type daySlots struct {
	Date  string          `json:"date"`
	Slots []slot          `json:"slots"`
	Open  []schedule.Span `json:"open"` // working hours, minutes from midnight
	Busy  []schedule.Span `json:"busy"` // taken parts of them, without any details
}

type slot struct {
	Time     string    `json:"time"` // "HH:MM" in the master's timezone
	StartsAt time.Time `json:"starts_at"`
}

// GetSlots returns free start times for a service:
// ?service_id=1&date=2026-10-26&days=7 (date defaults to today, days to 1, max 31).
func (h *PublicHandler) GetSlots(w http.ResponseWriter, r *http.Request) {
	m := h.master(w, r)
	if m == nil {
		return
	}
	q := r.URL.Query()
	serviceID, _ := strconv.ParseInt(q.Get("service_id"), 10, 64)
	s := h.service(w, r, m, serviceID)
	if s == nil {
		return
	}
	loc := masterLoc(m)
	now := time.Now()
	today := now.In(loc)
	start := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, loc)
	if d := q.Get("date"); d != "" {
		parsed, err := time.ParseInLocation("2006-01-02", d, loc)
		if err != nil {
			httpx.Error(w, r, http.StatusBadRequest, "date_invalid")
			return
		}
		start = parsed
	}
	days := 1
	if d := q.Get("days"); d != "" {
		n, err := strconv.Atoi(d)
		if err != nil || n < 1 || n > 31 {
			httpx.Error(w, r, http.StatusBadRequest, "date_invalid")
			return
		}
		days = n
	}
	end := start.AddDate(0, 0, days)

	ctx := r.Context()
	hours, err := loadHours(ctx, h.DB, m.ID)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	busy, err := loadBusy(ctx, h.DB, m.ID, start, end)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	in := slotsInput(m, hours, busy, s.DurationMin, now)

	out := make([]daySlots, 0, days)
	for d := start; d.Before(end); d = d.AddDate(0, 0, 1) {
		in.Date = d
		ds := daySlots{Date: d.Format("2006-01-02"), Slots: []slot{}}
		ds.Open, ds.Busy = schedule.DayLoad(in)
		for _, t := range schedule.Slots(in) {
			ds.Slots = append(ds.Slots, slot{Time: t.In(loc).Format("15:04"), StartsAt: t})
		}
		out = append(out, ds)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"timezone": m.Timezone, "days": out})
}

type bookRequest struct {
	ServiceID   int64     `json:"service_id"`
	StartsAt    time.Time `json:"starts_at"`
	ClientName  string    `json:"client_name"`
	ClientPhone string    `json:"client_phone"`
	ClientNote  string    `json:"client_note"`
	Locale      string    `json:"locale"`
}

type bookResponse struct {
	models.Booking
	CancelToken string `json:"cancel_token"`
	MasterName  string `json:"master_name"`
	MasterSlug  string `json:"master_slug"`
	Address     string `json:"address"`
	MasterPhone string `json:"master_phone"`
	Timezone    string `json:"timezone"`
}

func (h *PublicHandler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	m := h.master(w, r)
	if m == nil {
		return
	}
	var req bookRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	req.ClientName = strings.TrimSpace(req.ClientName)
	req.ClientNote = strings.TrimSpace(req.ClientNote)
	phone, ok := normalizePhone(req.ClientPhone)
	switch {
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
	if !i18n.IsSupported(req.Locale) {
		req.Locale = i18n.FromRequest(r)
	}
	s := h.service(w, r, m, req.ServiceID)
	if s == nil {
		return
	}

	ctx := r.Context()
	now := time.Now()
	startsAt := req.StartsAt
	endsAt := startsAt.Add(time.Duration(s.DurationMin) * time.Minute)

	hours, err := loadHours(ctx, h.DB, m.ID)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	dayStart := startsAt.Add(-24 * time.Hour)
	busy, err := loadBusy(ctx, h.DB, m.ID, dayStart, endsAt.Add(24*time.Hour))
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	if !schedule.Fits(slotsInput(m, hours, busy, s.DurationMin, now), startsAt) {
		httpx.Error(w, r, http.StatusConflict, "slot_unavailable")
		return
	}

	token := newToken()
	b, err := scanBooking(h.DB.QueryRow(ctx, `
		INSERT INTO bookings (master_id, service_id, service_name, price, duration_min,
			client_name, client_phone, client_note, client_locale, starts_at, ends_at, cancel_token)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING `+bookingCols,
		m.ID, s.ID, s.Name, s.Price, s.DurationMin, req.ClientName, phone, req.ClientNote,
		req.Locale, startsAt, endsAt, token))
	// The exclusion constraint catches two clients racing for one slot.
	if pgCode(err) == pgExclusionViolation {
		httpx.Error(w, r, http.StatusConflict, "slot_unavailable")
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusCreated, bookResponse{
		Booking: *b, CancelToken: token, MasterName: m.DisplayName, MasterSlug: m.Slug,
		Address: m.Address, MasterPhone: m.Phone, Timezone: m.Timezone,
	})
}

func (h *PublicHandler) bookingByToken(w http.ResponseWriter, r *http.Request) (*bookResponse, bool) {
	token := r.PathValue("token")
	row := h.DB.QueryRow(r.Context(), `SELECT b.id, b.service_id, b.service_name, b.price, b.duration_min,
		b.client_name, b.client_phone, b.client_note, b.client_locale, b.starts_at, b.ends_at, b.status,
		b.source, b.created_at, m.display_name, m.slug, m.address, m.phone, m.timezone
		FROM bookings b JOIN masters m ON m.id = b.master_id WHERE b.cancel_token = $1`, token)
	var resp bookResponse
	b := &resp.Booking
	err := row.Scan(&b.ID, &b.ServiceID, &b.ServiceName, &b.Price, &b.DurationMin, &b.ClientName,
		&b.ClientPhone, &b.ClientNote, &b.ClientLocale, &b.StartsAt, &b.EndsAt, &b.Status, &b.Source, &b.CreatedAt,
		&resp.MasterName, &resp.MasterSlug, &resp.Address, &resp.MasterPhone, &resp.Timezone)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusNotFound, "booking_not_found")
		return nil, false
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return nil, false
	}
	resp.CancelToken = token
	return &resp, true
}

func (h *PublicHandler) GetBooking(w http.ResponseWriter, r *http.Request) {
	if b, ok := h.bookingByToken(w, r); ok {
		httpx.JSON(w, http.StatusOK, b)
	}
}

// CancelBooking lets the client cancel a confirmed booking that hasn't started.
func (h *PublicHandler) CancelBooking(w http.ResponseWriter, r *http.Request) {
	tag, err := h.DB.Exec(r.Context(), `UPDATE bookings SET status = 'cancelled_client', updated_at = now()
		WHERE cancel_token = $1 AND status = 'confirmed' AND starts_at > now()`, r.PathValue("token"))
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	if tag.RowsAffected() == 0 {
		if _, ok := h.bookingByToken(w, r); ok {
			httpx.Error(w, r, http.StatusConflict, "booking_not_cancellable")
		}
		return
	}
	h.GetBooking(w, r)
}
