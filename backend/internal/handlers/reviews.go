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
	"kaikio/internal/models"
)

const (
	maxReviewText = 1000
	reviewsPage   = 20
	// A client may review a visit for this long after it.
	reviewWindow = 30 * 24 * time.Hour
	// The public page shows the average from this many reviews; one or two
	// say little about a master.
	minReviewsForAverage = 3
)

// Review is a client's rating of one visit, with the master's answer.
type Review struct {
	ID          int64      `json:"id"`
	Rating      int        `json:"rating"`
	Text        string     `json:"text"`
	Author      string     `json:"author"`
	ClientPhone string     `json:"client_phone,omitempty"` // only in the cabinet
	ServiceName string     `json:"service_name"`
	CreatedAt   time.Time  `json:"created_at"`
	Reply       string     `json:"reply"`
	RepliedAt   *time.Time `json:"replied_at"`
	// Why the master hid the text: rude, personal or off_topic; "" if shown.
	// The public page then gets only the stars, date, service and reason.
	HiddenReason string `json:"hidden_reason"`
}

var hideReasons = map[string]bool{"rude": true, "personal": true, "off_topic": true}

// RatingSummary counts every review, hidden ones too: hiding removes the
// text from the page, not the stars.
type RatingSummary struct {
	Average *float64 `json:"average"` // nil on the public page below minReviewsForAverage
	Count   int      `json:"count"`
}

// shortName is how a client is shown on the public page: "Айгерим К."
func shortName(name string) string {
	parts := strings.Fields(name)
	switch len(parts) {
	case 0:
		return ""
	case 1:
		return parts[0]
	}
	return parts[0] + " " + string([]rune(parts[1])[:1]) + "."
}

// canReview: the visit happened (marked completed, or confirmed and over)
// and not too long ago.
func canReview(b *models.Booking, now time.Time) bool {
	visit := b.Status == models.StatusCompleted || (b.Status == models.StatusConfirmed && b.EndsAt.Before(now))
	return visit && now.Sub(b.StartsAt) < reviewWindow
}

func ratingSummary(ctx context.Context, db *pgxpool.Pool, masterID int64) (RatingSummary, error) {
	var s RatingSummary
	err := db.QueryRow(ctx, `SELECT round(avg(rating), 1)::float8, count(*)
		FROM reviews WHERE master_id = $1`, masterID).Scan(&s.Average, &s.Count)
	return s, err
}

const reviewSelect = `SELECT r.id, r.rating, r.text, b.client_name, b.client_phone, b.service_name,
	r.created_at, r.reply, r.replied_at, COALESCE(r.hidden_reason, '') FROM reviews r JOIN bookings b ON b.id = r.booking_id`

func scanReview(row pgx.Row) (*Review, error) {
	var v Review
	err := row.Scan(&v.ID, &v.Rating, &v.Text, &v.Author, &v.ClientPhone, &v.ServiceName,
		&v.CreatedAt, &v.Reply, &v.RepliedAt, &v.HiddenReason)
	return &v, err
}

// listReviews returns the newest reviews before the id (0 for the first
// page), and whether there are more. The public page gets a short name, no
// phone, and of a hidden review only what publicReview keeps.
func listReviews(ctx context.Context, db *pgxpool.Pool, masterID, before int64, limit int, public bool) ([]Review, bool, error) {
	rows, err := db.Query(ctx, reviewSelect+` WHERE r.master_id = $1 AND ($2 = 0 OR r.id < $2)
		ORDER BY r.id DESC LIMIT $3`, masterID, before, limit+1)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	out := []Review{}
	for rows.Next() {
		v, err := scanReview(rows)
		if err != nil {
			return nil, false, err
		}
		if public {
			publicReview(v)
		}
		out = append(out, *v)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	more := len(out) > limit
	if more {
		out = out[:limit]
	}
	return out, more, nil
}

// publicReview strips what clients must not see on the master's page.
func publicReview(v *Review) {
	v.Author, v.ClientPhone = shortName(v.Author), ""
	if v.HiddenReason != "" {
		v.Text, v.Author, v.Reply, v.RepliedAt = "", "", "", nil
	}
}

func beforeParam(r *http.Request) int64 {
	n, _ := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
	return max(n, 0)
}

// ListReviews is the "all reviews" list on the master's public page.
func (h *PublicHandler) ListReviews(w http.ResponseWriter, r *http.Request) {
	m := h.master(w, r)
	if m == nil {
		return
	}
	reviews, more, err := listReviews(r.Context(), h.DB, m.ID, beforeParam(r), reviewsPage, true)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"reviews": reviews, "more": more})
}

// clientReview fills the review part of the client's booking page.
func (h *PublicHandler) clientReview(ctx context.Context, resp *bookResponse) error {
	v, err := scanReview(h.DB.QueryRow(ctx, reviewSelect+` WHERE r.booking_id = $1`, resp.ID))
	if errors.Is(err, pgx.ErrNoRows) {
		resp.CanReview = canReview(&resp.Booking, time.Now())
		return nil
	}
	if err != nil {
		return err
	}
	v.ClientPhone = ""
	resp.Review = v
	return nil
}

// CreateReview is the client rating their visit from their booking page.
func (h *PublicHandler) CreateReview(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Rating int    `json:"rating"`
		Text   string `json:"text"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	req.Text = strings.TrimSpace(req.Text)
	if req.Rating < 1 || req.Rating > 5 {
		httpx.Error(w, r, http.StatusBadRequest, "rating_invalid")
		return
	}
	if len([]rune(req.Text)) > maxReviewText {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	ctx := r.Context()
	b, err := scanBooking(h.DB.QueryRow(ctx, `SELECT `+bookingCols+` FROM bookings WHERE cancel_token = $1`, r.PathValue("token")))
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusNotFound, "booking_not_found")
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	if b.ReviewRating != nil {
		httpx.Error(w, r, http.StatusConflict, "review_exists")
		return
	}
	if !canReview(b, time.Now()) {
		httpx.Error(w, r, http.StatusConflict, "review_not_allowed")
		return
	}
	_, err = h.DB.Exec(ctx, `INSERT INTO reviews (booking_id, master_id, rating, text)
		SELECT id, master_id, $2, $3 FROM bookings WHERE id = $1`, b.ID, req.Rating, req.Text)
	// Two taps at once: the unique booking_id keeps it to one review.
	if pgCode(err) == pgUniqueViolation {
		httpx.Error(w, r, http.StatusConflict, "review_exists")
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	h.writeBooking(w, r, http.StatusCreated)
}

// ListReviews is the cabinet's list of every review in full.
func (h *MasterHandler) ListReviews(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	ctx := r.Context()
	rating, err := ratingSummary(ctx, h.DB, m.ID)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	reviews, more, err := listReviews(ctx, h.DB, m.ID, beforeParam(r), reviewsPage, false)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"rating": rating, "reviews": reviews, "more": more})
}

// UpdateReview sets the master's reply (empty removes it), or hides the
// text with a reason ("" shows it again).
func (h *MasterHandler) UpdateReview(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var req struct {
		Reply        *string `json:"reply"`
		HiddenReason *string `json:"hidden_reason"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	if req.HiddenReason != nil && *req.HiddenReason != "" && !hideReasons[*req.HiddenReason] {
		httpx.Error(w, r, http.StatusBadRequest, "hide_reason_invalid")
		return
	}
	if req.Reply != nil {
		*req.Reply = strings.TrimSpace(*req.Reply)
		if len([]rune(*req.Reply)) > maxReviewText {
			httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
			return
		}
	}
	ctx := r.Context()
	tag, err := h.DB.Exec(ctx, `UPDATE reviews SET
		reply = COALESCE($3, reply),
		replied_at = CASE WHEN $3::text IS NULL THEN replied_at WHEN $3 = '' THEN NULL ELSE now() END,
		hidden_reason = CASE WHEN $4::text IS NULL THEN hidden_reason ELSE NULLIF($4, '') END
		WHERE id = $1 AND master_id = $2`, id, m.ID, req.Reply, req.HiddenReason)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, r, http.StatusNotFound, "review_not_found")
		return
	}
	v, err := scanReview(h.DB.QueryRow(ctx, reviewSelect+` WHERE r.id = $1`, id))
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusOK, v)
}
