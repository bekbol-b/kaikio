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
	"kaikio/internal/middleware"
	"kaikio/internal/models"
	"kaikio/internal/schedule"
	"kaikio/internal/storage"
)

// MasterHandler serves the master's own cabinet: profile, services,
// schedule and bookings. Every route requires auth.
type MasterHandler struct {
	DB     *pgxpool.Pool
	Photos storage.Store
	Notify *Notifier
}

func NewMasterHandler(db *pgxpool.Pool) *MasterHandler {
	return &MasterHandler{DB: db}
}

// current loads the signed-in user's master profile, writing an error
// response and returning nil if there is none.
func (h *MasterHandler) current(w http.ResponseWriter, r *http.Request) *models.Master {
	m, err := masterByUser(r.Context(), h.DB, middleware.UserID(r))
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusNotFound, "profile_required")
		return nil
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return nil
	}
	return m
}

func (h *MasterHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	if m := h.current(w, r); m != nil {
		httpx.JSON(w, http.StatusOK, m)
	}
}

type profileRequest struct {
	Slug        string `json:"slug"`
	DisplayName string `json:"display_name"`
	Bio         string `json:"bio"`
	// About is left as it is when the request has none.
	About map[string]string `json:"about"`
	// Translations are left as they are when the request has none.
	Translations map[string]models.MasterText `json:"translations"`
	Phone        string                       `json:"phone"`
	Address      string                       `json:"address"`
	Instagram    string                       `json:"instagram"`
	Locale       string                       `json:"locale"`
	SlotStepMin  int                          `json:"slot_step_min"`
	IsPublished  *bool                        `json:"is_published"`
}

var allowedSteps = map[int]bool{5: true, 10: true, 15: true, 20: true, 30: true, 60: true}

// PutProfile creates the profile on first save and updates it afterwards.
// A new profile gets Mon–Sat 10:00–19:00 working hours to start from.
func (h *MasterHandler) PutProfile(w http.ResponseWriter, r *http.Request) {
	var req profileRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	req.Slug = strings.ToLower(strings.TrimSpace(req.Slug))
	req.DisplayName = strings.TrimSpace(req.DisplayName)
	switch {
	case !slugRe.MatchString(req.Slug):
		httpx.Error(w, r, http.StatusBadRequest, "slug_invalid")
		return
	case reservedSlugs[req.Slug]:
		httpx.Error(w, r, http.StatusBadRequest, "slug_reserved")
		return
	case req.DisplayName == "":
		httpx.Error(w, r, http.StatusBadRequest, "name_required")
		return
	}
	if req.Locale == "" {
		req.Locale = i18n.FromRequest(r)
	}
	if !i18n.IsSupported(req.Locale) {
		httpx.Error(w, r, http.StatusBadRequest, "locale_invalid")
		return
	}
	if req.SlotStepMin == 0 {
		req.SlotStepMin = 15
	}
	if !allowedSteps[req.SlotStepMin] {
		httpx.Error(w, r, http.StatusBadRequest, "slot_step_invalid")
		return
	}
	if req.Phone != "" {
		p, ok := normalizePhone(req.Phone)
		if !ok {
			httpx.Error(w, r, http.StatusBadRequest, "phone_invalid")
			return
		}
		req.Phone = p
	}
	ig, ok := normalizeInstagram(req.Instagram)
	if !ok {
		httpx.Error(w, r, http.StatusBadRequest, "instagram_invalid")
		return
	}
	req.Instagram = ig
	if req.About != nil {
		about, ok := cleanBlocks(req.About, aboutBlocks)
		if !ok {
			httpx.Error(w, r, http.StatusBadRequest, "details_invalid")
			return
		}
		req.About = about
	}
	if req.Translations != nil {
		texts, ok := cleanMasterTexts(req.Translations)
		if !ok {
			httpx.Error(w, r, http.StatusBadRequest, "translation_invalid")
			return
		}
		req.Translations = texts
	}
	published := true
	if req.IsPublished != nil {
		published = *req.IsPublished
	}

	ctx := r.Context()
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	defer tx.Rollback(ctx)

	var inserted bool
	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO masters (user_id, slug, display_name, bio, phone, address, locale, slot_step_min, is_published, instagram,
			about, translations)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, COALESCE($11::jsonb, '{}'), COALESCE($12::jsonb, '{}'))
		ON CONFLICT (user_id) DO UPDATE SET
			slug = EXCLUDED.slug, display_name = EXCLUDED.display_name, bio = EXCLUDED.bio,
			about = COALESCE($11::jsonb, masters.about), translations = COALESCE($12::jsonb, masters.translations),
			phone = EXCLUDED.phone, address = EXCLUDED.address, locale = EXCLUDED.locale,
			instagram = EXCLUDED.instagram,
			slot_step_min = EXCLUDED.slot_step_min, is_published = EXCLUDED.is_published,
			updated_at = now()
		RETURNING id, (xmax = 0)`,
		middleware.UserID(r), req.Slug, req.DisplayName, strings.TrimSpace(req.Bio), req.Phone,
		strings.TrimSpace(req.Address), req.Locale, req.SlotStepMin, published, req.Instagram, jsonOrNull(req.About),
		jsonOrNull(req.Translations),
	).Scan(&id, &inserted)
	if pgCode(err) == pgUniqueViolation {
		httpx.Error(w, r, http.StatusConflict, "slug_taken")
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	if inserted {
		if _, err := tx.Exec(ctx, `INSERT INTO working_hours (master_id, weekday, start_time, end_time)
			SELECT $1, d, '10:00', '19:00' FROM generate_series(1, 6) AS d`, id); err != nil {
			httpx.Error(w, r, http.StatusInternalServerError, "internal")
			return
		}
	}
	if err := tx.Commit(ctx); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}

	m, err := masterByUser(ctx, h.DB, middleware.UserID(r))
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	status := http.StatusOK
	if inserted {
		status = http.StatusCreated
	}
	httpx.JSON(w, status, m)
}

// --- Services ---

type serviceRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// Details is left as it is when the request has none.
	Details map[string]string `json:"details"`
	// Translations are left as they are when the request has none.
	Translations map[string]models.ServiceText `json:"translations"`
	Price        int                           `json:"price"`
	DurationMin  int                           `json:"duration_min"`
	IsActive     *bool                         `json:"is_active"`
	SortOrder    int                           `json:"sort_order"`
}

func (req *serviceRequest) validate(w http.ResponseWriter, r *http.Request) bool {
	req.Name = strings.TrimSpace(req.Name)
	req.Description = strings.TrimSpace(req.Description)
	if req.Details != nil {
		details, ok := cleanBlocks(req.Details, serviceBlocks)
		if !ok {
			httpx.Error(w, r, http.StatusBadRequest, "details_invalid")
			return false
		}
		req.Details = details
	}
	if req.Translations != nil {
		texts, ok := cleanServiceTexts(req.Translations)
		if !ok {
			httpx.Error(w, r, http.StatusBadRequest, "translation_invalid")
			return false
		}
		req.Translations = texts
	}
	switch {
	case req.Name == "":
		httpx.Error(w, r, http.StatusBadRequest, "name_required")
	case req.Price < 0 || req.Price > 10_000_000:
		httpx.Error(w, r, http.StatusBadRequest, "price_invalid")
	case req.DurationMin < 5 || req.DurationMin > 720:
		httpx.Error(w, r, http.StatusBadRequest, "duration_invalid")
	default:
		return true
	}
	return false
}

func (h *MasterHandler) ListServices(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	services, err := listServices(r.Context(), h.DB, m.ID, false)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusOK, services)
}

func (h *MasterHandler) CreateService(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	var req serviceRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	if !req.validate(w, r) {
		return
	}
	active := req.IsActive == nil || *req.IsActive
	s, err := scanService(h.DB.QueryRow(r.Context(), `
		INSERT INTO services (master_id, name, description, price, duration_min, is_active, sort_order, details, translations)
		VALUES ($1, $2, $3, $4, $5, $6, $7, COALESCE($8::jsonb, '{}'), COALESCE($9::jsonb, '{}')) RETURNING `+serviceCols,
		m.ID, req.Name, req.Description, req.Price, req.DurationMin, active, req.SortOrder, jsonOrNull(req.Details),
		jsonOrNull(req.Translations)))
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusCreated, s)
}

func (h *MasterHandler) UpdateService(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		httpx.Error(w, r, http.StatusNotFound, "service_not_found")
		return
	}
	var req serviceRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	if !req.validate(w, r) {
		return
	}
	active := req.IsActive == nil || *req.IsActive
	s, err := scanService(h.DB.QueryRow(r.Context(), `
		UPDATE services SET name = $3, description = $4, price = $5, duration_min = $6,
			is_active = $7, sort_order = $8, details = COALESCE($9::jsonb, details),
			translations = COALESCE($10::jsonb, translations), updated_at = now()
		WHERE id = $1 AND master_id = $2 RETURNING `+serviceCols,
		id, m.ID, req.Name, req.Description, req.Price, req.DurationMin, active, req.SortOrder, jsonOrNull(req.Details),
		jsonOrNull(req.Translations)))
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusNotFound, "service_not_found")
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusOK, s)
}

// DeleteService removes the service; past bookings keep their snapshot.
func (h *MasterHandler) DeleteService(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	tag, err := h.DB.Exec(r.Context(), `DELETE FROM services WHERE id = $1 AND master_id = $2`, id, m.ID)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, r, http.StatusNotFound, "service_not_found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Schedule ---

type scheduleResponse struct {
	Timezone     string                `json:"timezone"`
	Template     string                `json:"template"`
	Cycle        *cycleJSON            `json:"cycle"`
	WorkingHours []models.WorkingHours `json:"working_hours"`
	TimeOff      []models.TimeOff      `json:"time_off"`
}

// cycleJSON is a shift pattern: On working days, then Off days off,
// starting with a working day on Start (YYYY-MM-DD).
type cycleJSON struct {
	On    int    `json:"on"`
	Off   int    `json:"off"`
	Start string `json:"start"`
}

var scheduleTemplates = map[string]bool{"5/2": true, "6/1": true, "2/2": true, "evening": true, "custom": true}

func (h *MasterHandler) GetSchedule(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	ctx := r.Context()
	hours, err := loadHours(ctx, h.DB, m.ID)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	resp := scheduleResponse{Timezone: m.Timezone, Template: m.ScheduleTemplate,
		WorkingHours: []models.WorkingHours{}, TimeOff: []models.TimeOff{}}
	if c := masterCycle(m); c.On > 0 {
		resp.Cycle = &cycleJSON{On: c.On, Off: c.Off, Start: c.Start.Format(time.DateOnly)}
	}
	for _, iv := range hours {
		resp.WorkingHours = append(resp.WorkingHours, models.WorkingHours{
			Weekday: iv.Weekday, Start: schedule.FormatHHMM(iv.StartMin), End: schedule.FormatHHMM(iv.EndMin),
		})
	}
	rows, err := h.DB.Query(ctx, `SELECT id, starts_at, ends_at, reason FROM time_off
		WHERE master_id = $1 AND ends_at > now() ORDER BY starts_at`, m.ID)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	defer rows.Close()
	for rows.Next() {
		var t models.TimeOff
		if err := rows.Scan(&t.ID, &t.StartsAt, &t.EndsAt, &t.Reason); err != nil {
			httpx.Error(w, r, http.StatusInternalServerError, "internal")
			return
		}
		resp.TimeOff = append(resp.TimeOff, t)
	}
	httpx.JSON(w, http.StatusOK, resp)
}

// PutWorkingHours replaces the whole weekly schedule, the template it came
// from and the shift cycle. Without a cycle every week follows the hours.
func (h *MasterHandler) PutWorkingHours(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	var req struct {
		WorkingHours []models.WorkingHours `json:"working_hours"`
		Template     string                `json:"template"`
		Cycle        *cycleJSON            `json:"cycle"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	if req.Template == "" {
		req.Template = "custom"
	}
	if !scheduleTemplates[req.Template] {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	var cycleOn, cycleOff *int
	var cycleStart *time.Time
	if c := req.Cycle; c != nil {
		start, err := time.Parse(time.DateOnly, c.Start)
		if err != nil || c.On < 1 || c.On > 14 || c.Off < 1 || c.Off > 14 {
			httpx.Error(w, r, http.StatusBadRequest, "cycle_invalid")
			return
		}
		cycleOn, cycleOff, cycleStart = &c.On, &c.Off, &start
	} else if req.Template == "2/2" {
		httpx.Error(w, r, http.StatusBadRequest, "cycle_invalid")
		return
	}
	var ivs []schedule.Interval
	for _, wh := range req.WorkingHours {
		s, err1 := schedule.ParseHHMM(wh.Start)
		e, err2 := schedule.ParseHHMM(wh.End)
		if err1 != nil || err2 != nil {
			httpx.Error(w, r, http.StatusBadRequest, "hours_invalid")
			return
		}
		ivs = append(ivs, schedule.Interval{Weekday: wh.Weekday, StartMin: s, EndMin: e})
	}
	if err := schedule.ValidateWeek(ivs); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "hours_invalid")
		return
	}

	ctx := r.Context()
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `UPDATE masters SET schedule_template = $2, cycle_on = $3, cycle_off = $4,
		cycle_start = $5, updated_at = now() WHERE id = $1`,
		m.ID, req.Template, cycleOn, cycleOff, cycleStart); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	if _, err := tx.Exec(ctx, `DELETE FROM working_hours WHERE master_id = $1`, m.ID); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	for _, iv := range ivs {
		if _, err := tx.Exec(ctx, `INSERT INTO working_hours (master_id, weekday, start_time, end_time)
			VALUES ($1, $2, $3::time, $4::time)`,
			m.ID, iv.Weekday, schedule.FormatHHMM(iv.StartMin), schedule.FormatHHMM(iv.EndMin)); err != nil {
			httpx.Error(w, r, http.StatusInternalServerError, "internal")
			return
		}
	}
	if err := tx.Commit(ctx); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	h.GetSchedule(w, r)
}

func (h *MasterHandler) CreateTimeOff(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	var req struct {
		StartsAt string `json:"starts_at"`
		EndsAt   string `json:"ends_at"`
		Reason   string `json:"reason"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	loc := masterLoc(m)
	s, err1 := parseLocalTime(req.StartsAt, loc)
	e, err2 := parseLocalTime(req.EndsAt, loc)
	if err1 != nil || err2 != nil || !s.Before(e) {
		httpx.Error(w, r, http.StatusBadRequest, "time_off_invalid")
		return
	}
	var t models.TimeOff
	err := h.DB.QueryRow(r.Context(), `INSERT INTO time_off (master_id, starts_at, ends_at, reason)
		VALUES ($1, $2, $3, $4) RETURNING id, starts_at, ends_at, reason`,
		m.ID, s, e, strings.TrimSpace(req.Reason)).Scan(&t.ID, &t.StartsAt, &t.EndsAt, &t.Reason)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusCreated, t)
}

func (h *MasterHandler) DeleteTimeOff(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	tag, err := h.DB.Exec(r.Context(), `DELETE FROM time_off WHERE id = $1 AND master_id = $2`, id, m.ID)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, r, http.StatusNotFound, "not_found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Bookings ---

// ListBookings returns bookings starting in [from, to] (dates in the
// master's timezone, both inclusive). Defaults to today and the next 30 days.
func (h *MasterHandler) ListBookings(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	loc := masterLoc(m)
	now := time.Now().In(loc)
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	to := from.AddDate(0, 0, 31)
	if s := r.URL.Query().Get("from"); s != "" {
		d, err := time.ParseInLocation("2006-01-02", s, loc)
		if err != nil {
			httpx.Error(w, r, http.StatusBadRequest, "date_invalid")
			return
		}
		from = d
	}
	if s := r.URL.Query().Get("to"); s != "" {
		d, err := time.ParseInLocation("2006-01-02", s, loc)
		if err != nil {
			httpx.Error(w, r, http.StatusBadRequest, "date_invalid")
			return
		}
		to = d.AddDate(0, 0, 1)
	}
	if !from.Before(to) || to.Sub(from) > 370*24*time.Hour {
		httpx.Error(w, r, http.StatusBadRequest, "date_invalid")
		return
	}

	rows, err := h.DB.Query(r.Context(), `SELECT `+bookingCols+` FROM bookings
		WHERE master_id = $1 AND starts_at >= $2 AND starts_at < $3 ORDER BY starts_at`, m.ID, from, to)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	defer rows.Close()
	out := []models.Booking{}
	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			httpx.Error(w, r, http.StatusInternalServerError, "internal")
			return
		}
		out = append(out, *b)
	}
	httpx.JSON(w, http.StatusOK, out)
}

var masterStatuses = map[string]bool{
	models.StatusConfirmed:       true,
	models.StatusCancelledMaster: true,
	models.StatusCompleted:       true,
	models.StatusNoShow:          true,
}

// UpdateBooking lets the master cancel a booking or mark how it went.
func (h *MasterHandler) UpdateBooking(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var req struct {
		Status  string `json:"status"`
		Message string `json:"message"` // to the client, when the master cancels
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	req.Message = strings.TrimSpace(req.Message)
	if !masterStatuses[req.Status] {
		httpx.Error(w, r, http.StatusBadRequest, "status_invalid")
		return
	}
	if len([]rune(req.Message)) > maxMasterMessage {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	b, err := scanBooking(h.DB.QueryRow(r.Context(), `UPDATE bookings SET status = $3, updated_at = now(),
		master_message = CASE WHEN $3 = 'cancelled_master' THEN $4 ELSE master_message END
		WHERE id = $1 AND master_id = $2 RETURNING `+bookingCols, id, m.ID, req.Status, req.Message))
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, r, http.StatusNotFound, "booking_not_found")
	case pgCode(err) == pgExclusionViolation:
		httpx.Error(w, r, http.StatusConflict, "slot_unavailable")
	case err != nil:
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
	default:
		if b.Status == models.StatusCancelledMaster {
			h.Notify.Notify(b.ID, evMasterCancel, time.Time{})
		}
		httpx.JSON(w, http.StatusOK, b)
	}
}

const maxMasterMessage = 500

// MoveBooking moves a confirmed booking to another time, for when the master
// can't make it. The client sees the old time and the message on their
// booking page until they accept the new time or pick another one.
func (h *MasterHandler) MoveBooking(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var req struct {
		StartsAt string `json:"starts_at"` // local "YYYY-MM-DDTHH:MM"
		Message  string `json:"message"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	req.Message = strings.TrimSpace(req.Message)
	startsAt, err := parseLocalTime(req.StartsAt, masterLoc(m))
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "booking_time_invalid")
		return
	}
	if len([]rune(req.Message)) > maxMasterMessage {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	ctx := r.Context()
	var status string
	var old time.Time
	err = h.DB.QueryRow(ctx, `SELECT status, starts_at FROM bookings WHERE id = $1 AND master_id = $2`, id, m.ID).Scan(&status, &old)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusNotFound, "booking_not_found")
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	if status != models.StatusConfirmed {
		httpx.Error(w, r, http.StatusConflict, "booking_not_reschedulable")
		return
	}
	// moved_from keeps the time the client originally chose across repeated
	// moves, and is cleared when the booking goes back to that time. The
	// status check repeats here in case the client cancelled meanwhile.
	b, err := scanBooking(h.DB.QueryRow(ctx, `UPDATE bookings SET
		moved_from = NULLIF(COALESCE(moved_from, starts_at), $3),
		starts_at = $3, ends_at = $3 + duration_min * interval '1 minute',
		master_message = $4, updated_at = now(), reminded_24h_at = NULL, reminded_2h_at = NULL
		WHERE id = $1 AND master_id = $2 AND status = 'confirmed' RETURNING `+bookingCols, id, m.ID, startsAt, req.Message))
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, r, http.StatusConflict, "booking_not_reschedulable")
	case pgCode(err) == pgExclusionViolation:
		httpx.Error(w, r, http.StatusConflict, "slot_unavailable")
	case err != nil:
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
	default:
		h.Notify.Notify(b.ID, evMasterMoved, old)
		httpx.JSON(w, http.StatusOK, b)
	}
}
