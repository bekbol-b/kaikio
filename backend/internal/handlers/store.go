package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"kaikio/internal/models"
	"kaikio/internal/schedule"
)

const masterCols = `id, user_id, slug, display_name, bio, about, translations, phone, address, timezone, locale,
	slot_step_min, booking_horizon_days, min_notice_min, is_published, instagram,
	schedule_template, cycle_on, cycle_off, cycle_start, created_at, updated_at`

func scanMaster(row pgx.Row) (*models.Master, error) {
	var m models.Master
	err := row.Scan(&m.ID, &m.UserID, &m.Slug, &m.DisplayName, &m.Bio, &m.About, &m.Translations, &m.Phone, &m.Address,
		&m.Timezone, &m.Locale, &m.SlotStepMin, &m.BookingHorizonDays, &m.MinNoticeMin,
		&m.IsPublished, &m.Instagram, &m.ScheduleTemplate, &m.CycleOn, &m.CycleOff, &m.CycleStart,
		&m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func masterByUser(ctx context.Context, db *pgxpool.Pool, userID int64) (*models.Master, error) {
	return scanMaster(db.QueryRow(ctx, `SELECT `+masterCols+` FROM masters WHERE user_id = $1`, userID))
}

func masterBySlug(ctx context.Context, db *pgxpool.Pool, slug string) (*models.Master, error) {
	return scanMaster(db.QueryRow(ctx,
		`SELECT `+masterCols+` FROM masters WHERE slug = $1 AND is_published`, strings.ToLower(slug)))
}

// masterLoc is the master's time zone.
func masterLoc(m *models.Master) *time.Location {
	return schedule.Location(m.Timezone)
}

const bookingCols = `id, service_id, service_name, price, duration_min, client_name, client_phone,
	client_note, client_locale, starts_at, ends_at, status, source, created_at, master_message, moved_from, cancel_token,
	(SELECT rating FROM reviews WHERE reviews.booking_id = bookings.id)`

func scanBooking(row pgx.Row) (*models.Booking, error) {
	var b models.Booking
	if err := row.Scan(&b.ID, &b.ServiceID, &b.ServiceName, &b.Price, &b.DurationMin, &b.ClientName,
		&b.ClientPhone, &b.ClientNote, &b.ClientLocale, &b.StartsAt, &b.EndsAt, &b.Status, &b.Source, &b.CreatedAt,
		&b.MasterMessage, &b.MovedFrom, &b.ClientToken, &b.ReviewRating); err != nil {
		return nil, err
	}
	return &b, nil
}

func pgCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

const (
	pgUniqueViolation    = "23505"
	pgExclusionViolation = "23P01"
	pgCheckViolation     = "23514"
)

var slugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$`)

// Slugs that would clash with routes on kaikio.com or look official.
var reservedSlugs = map[string]bool{
	"api": true, "app": true, "www": true, "health": true, "admin": true, "login": true,
	"register": true, "signup": true, "signin": true, "logout": true, "static": true,
	"assets": true, "book": true, "booking": true, "bookings": true, "b": true, "m": true,
	"master": true, "masters": true, "help": true, "support": true, "about": true,
	"terms": true, "privacy": true, "pricing": true, "blog": true, "kaikio": true,
	"landing": true, "index": true, "favicon": true, "robots": true, "sitemap": true,
	"services": true, "schedule": true, "profile": true, "sw": true, "manifest": true, "icon": true,
	"pro": true, "business": true, "my": true, "me": true, "account": true, "clients": true, "today": true,
	"calendar": true, "share": true, "setup": true, "staging": true, "new": true,
}

var phoneJunk = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", " ", "")
var phoneRe = regexp.MustCompile(`^\+?[0-9]{9,15}$`)

// normalizePhone strips formatting and brings Kyrgyz numbers to one form,
// +996XXXXXXXXX, so one client is one phone in the master's client base.
func normalizePhone(p string) (string, bool) {
	p = phoneJunk.Replace(strings.TrimSpace(p))
	digits := strings.TrimPrefix(p, "+")
	switch {
	case len(digits) == 9 && !strings.HasPrefix(p, "+") && digits[0] != '0':
		p = "+996" + digits
	case len(digits) == 10 && digits[0] == '0':
		p = "+996" + digits[1:]
	case len(digits) == 12 && strings.HasPrefix(digits, "996"):
		p = "+" + digits
	}
	// A Kyrgyz number is always +996 and nine digits; a wrong length is a typo, not a foreign number.
	if strings.HasPrefix(p, "+996") && len(p) != 13 {
		return p, false
	}
	return p, phoneRe.MatchString(p)
}

var instagramRe = regexp.MustCompile(`^[A-Za-z0-9._]{1,30}$`)

// normalizeInstagram accepts "@name", "name" or a profile URL and returns the bare username.
func normalizeInstagram(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", true
	}
	for _, prefix := range []string{"https://", "http://", "www.", "instagram.com/"} {
		s = strings.TrimPrefix(s, prefix)
	}
	s = strings.TrimPrefix(s, "@")
	s = strings.TrimSuffix(strings.SplitN(s, "?", 2)[0], "/")
	return s, instagramRe.MatchString(s)
}

func newToken() string {
	b := make([]byte, 24)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// parseLocalTime accepts RFC3339 or "2006-01-02T15:04" in the master's timezone.
func parseLocalTime(s string, loc *time.Location) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	return time.ParseInLocation("2006-01-02T15:04", s, loc)
}
