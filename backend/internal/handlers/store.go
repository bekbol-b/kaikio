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

const serviceCols = `id, master_id, name, description, details, translations, price, duration_min, is_active, sort_order`

func scanService(row pgx.Row) (*models.Service, error) {
	var s models.Service
	if err := row.Scan(&s.ID, &s.MasterID, &s.Name, &s.Description, &s.Details, &s.Translations, &s.Price, &s.DurationMin,
		&s.IsActive, &s.SortOrder); err != nil {
		return nil, err
	}
	return &s, nil
}

func listServices(ctx context.Context, db *pgxpool.Pool, masterID int64, onlyActive bool) ([]models.Service, error) {
	q := `SELECT ` + serviceCols + ` FROM services WHERE master_id = $1`
	if onlyActive {
		q += ` AND is_active`
	}
	rows, err := db.Query(ctx, q+` ORDER BY sort_order, id`, masterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Service{}
	for rows.Next() {
		s, err := scanService(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *s)
	}
	return out, rows.Err()
}

func loadHours(ctx context.Context, db *pgxpool.Pool, masterID int64) ([]schedule.Interval, error) {
	rows, err := db.Query(ctx, `SELECT weekday,
		EXTRACT(HOUR FROM start_time)::int * 60 + EXTRACT(MINUTE FROM start_time)::int,
		CASE WHEN end_time = '00:00' THEN 1440
		     ELSE EXTRACT(HOUR FROM end_time)::int * 60 + EXTRACT(MINUTE FROM end_time)::int END
		FROM working_hours WHERE master_id = $1 ORDER BY weekday, start_time`, masterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []schedule.Interval
	for rows.Next() {
		var iv schedule.Interval
		if err := rows.Scan(&iv.Weekday, &iv.StartMin, &iv.EndMin); err != nil {
			return nil, err
		}
		out = append(out, iv)
	}
	return out, rows.Err()
}

// loadBusy returns confirmed bookings and time off overlapping [from, to).
// loadBusy returns confirmed bookings and time off overlapping [from, to),
// leaving out the booking exceptBooking (0 for none) that is being moved.
func loadBusy(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, masterID int64, from, to time.Time, exceptBooking int64) ([]schedule.Busy, error) {
	rows, err := q.Query(ctx, `
		SELECT starts_at, ends_at FROM bookings
		 WHERE master_id = $1 AND status = 'confirmed' AND starts_at < $3 AND ends_at > $2 AND id <> $4
		UNION ALL
		SELECT starts_at, ends_at FROM time_off
		 WHERE master_id = $1 AND starts_at < $3 AND ends_at > $2`, masterID, from, to, exceptBooking)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []schedule.Busy
	for rows.Next() {
		var b schedule.Busy
		if err := rows.Scan(&b.Start, &b.End); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func masterLoc(m *models.Master) *time.Location {
	if loc, err := time.LoadLocation(m.Timezone); err == nil {
		return loc
	}
	loc, _ := time.LoadLocation("Asia/Bishkek")
	return loc
}

// masterCycle is the master's shift cycle, or the zero Cycle (every day
// follows the weekly hours).
func masterCycle(m *models.Master) schedule.Cycle {
	if m.CycleOn == nil || m.CycleOff == nil || m.CycleStart == nil {
		return schedule.Cycle{}
	}
	return schedule.Cycle{On: *m.CycleOn, Off: *m.CycleOff, Start: *m.CycleStart}
}

func slotsInput(m *models.Master, hours []schedule.Interval, busy []schedule.Busy, durationMin int, now time.Time) schedule.SlotsInput {
	return schedule.SlotsInput{
		Loc:      masterLoc(m),
		Hours:    hours,
		Cycle:    masterCycle(m),
		Busy:     busy,
		Duration: time.Duration(durationMin) * time.Minute,
		Step:     time.Duration(m.SlotStepMin) * time.Minute,
		Earliest: now.Add(time.Duration(m.MinNoticeMin) * time.Minute),
		Latest:   now.AddDate(0, 0, m.BookingHorizonDays),
	}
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
